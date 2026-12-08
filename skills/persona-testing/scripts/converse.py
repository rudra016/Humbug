#!/usr/bin/env python3
"""Talk to a conversational bot one turn at a time, and log every turn.

  converse.py -c bot.json start <run> [caller-id]   open a conversation, print the bot's first reply
                                                    (--overwrite replaces an earlier run's transcript)
  converse.py -c bot.json say <run> "<message>"     send one caller turn, print the reply
  converse.py -c bot.json end <run>                 close the conversation
  converse.py -c bot.json show <run>                print the conversation so far

bot.json says how to reach the bot (see references/adapter-config.md). Transcripts go to
transcripts/<run>.jsonl next to bot.json. Standard library only, Python 3.8+.
"""
import argparse
import datetime as dt
import json
import os
import re
import socket
import subprocess
import sys
import time
import urllib.error
import urllib.request
import uuid

PLACEHOLDER = re.compile(r"\{\{(\w+)\}\}")
ENV_VAR = re.compile(r"\$\{(\w+)\}")


def fail(msg, code=1):
    print(msg, file=sys.stderr)
    sys.exit(code)


def load_env_file(path):
    if not os.path.exists(path):
        fail(f"env_file {path} not found")
    for line in open(path, encoding="utf-8"):
        line = line.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        key, value = line.split("=", 1)
        key = key.strip()
        if key.startswith("export "):
            key = key[len("export "):].strip()
        os.environ.setdefault(key, value.strip().strip('"').strip("'"))


def expand_env(text):
    def sub(m):
        if m.group(1) not in os.environ:
            fail(f"bot.json uses ${{{m.group(1)}}}, which isn't set (export it or add env_file)")
        return os.environ[m.group(1)]
    return ENV_VAR.sub(sub, text)


def fill(template, ctx):
    """Fill {{placeholders}} and ${ENV} in a JSON template. A string that is only a
    placeholder keeps the value's type, so "{{history}}" becomes a list."""
    if isinstance(template, dict):
        return {k: fill(v, ctx) for k, v in template.items()}
    if isinstance(template, list):
        return [fill(v, ctx) for v in template]
    if not isinstance(template, str):
        return template
    whole = PLACEHOLDER.fullmatch(template)
    if whole:
        return ctx.get(whole.group(1), "")
    # Env first, so a ${...} inside the caller's message is never expanded.
    return PLACEHOLDER.sub(lambda m: str(ctx.get(m.group(1), "")), expand_env(template))


def get_path(data, path):
    """Values at a dotted path: `a.b`, `items[0].text`, `segments[].text` ([] walks a list).
    An empty path is the whole response."""
    values = [data]
    for part in re.findall(r"[^.\[\]]+|\[-?\d*\]", path or ""):
        found = []
        for v in values:
            if part == "[]":
                if isinstance(v, list):
                    found.extend(v)
            elif part.startswith("["):
                i = int(part[1:-1])
                if isinstance(v, list) and -len(v) <= i < len(v):
                    found.append(v[i])
            elif isinstance(v, dict) and part in v:
                found.append(v[part])
        values = found
    return values


class Bot:
    def __init__(self, config_path):
        self.path = os.path.abspath(config_path)
        self.dir = os.path.dirname(self.path)
        with open(self.path, encoding="utf-8") as f:
            self.cfg = json.load(f)
        if self.cfg.get("env_file"):
            load_env_file(os.path.join(self.dir, self.cfg["env_file"]))
        missing = sorted(set(ENV_VAR.findall(json.dumps(self.cfg))) - set(os.environ))
        if missing:
            fail(f"bot.json uses {', '.join('${' + m + '}' for m in missing)}, not set (export it or add env_file)")
        self.timeout = self.cfg.get("timeout_s", 60)
        self.max_turns = self.cfg.get("max_turns", 20)
        self.response = self.cfg.get("response", {})

    def has(self, event):
        return bool(self.cfg.get(event)) or self.cfg.get("adapter") == "command"

    def send(self, event, ctx):
        """Returns (parsed response or None, error text or None, seconds)."""
        start = time.time()
        try:
            if self.cfg.get("adapter") == "command":
                body, err = self._command(event, ctx)
            else:
                body, err = self._http(event, ctx)
        except (socket.timeout, TimeoutError, subprocess.TimeoutExpired):
            body, err = None, f"timed out after {self.timeout}s"
        return body, err, time.time() - start

    def _http(self, event, ctx):
        req_cfg = self.cfg[event]
        headers = {k: fill(v, ctx) for k, v in {**self.cfg.get("headers", {}),
                                                 **req_cfg.get("headers", {})}.items()}
        data = None
        if "body" in req_cfg:
            data = json.dumps(fill(req_cfg["body"], ctx)).encode()
            headers.setdefault("content-type", "application/json")
        req = urllib.request.Request(fill(req_cfg["url"], ctx), data=data, headers=headers,
                                     method=req_cfg.get("method", "POST"))
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as r:
                return parse(r.read().decode("utf-8", "replace")), None
        except urllib.error.HTTPError as e:
            return parse(e.read().decode("utf-8", "replace")), f"HTTP {e.code}"
        except urllib.error.URLError as e:
            return None, f"can't reach {req.full_url}: {e.reason}"

    def _command(self, event, ctx):
        payload = {"event": event, **{k: ctx[k] for k in ("run", "caller", "session", "message", "history", "turn")}}
        p = subprocess.run(self.cfg["command"], input=json.dumps(payload), capture_output=True,
                           text=True, cwd=self.dir, timeout=self.timeout)
        if p.returncode != 0:
            return parse(p.stdout), f"command exited {p.returncode}: {p.stderr.strip()[-500:]}"
        return parse(p.stdout), None

    def read(self, body):
        """Map a response to (reply lines, session id or None, end label or None, notes)."""
        if body is None:
            return [], None, None, []
        if isinstance(body, str):  # a plain-text response is the reply
            return [body.strip()] if body.strip() else [], None, None, []
        lines = [str(v) for v in get_path(body, self.response.get("reply", "")) if str(v).strip()]
        session = None
        if self.response.get("session"):
            found = get_path(body, self.response["session"])
            session = str(found[0]) if found and found[0] not in (None, "") else None
        ended = next((label for path, label in self.response.get("ends", {}).items()
                      if any(get_path(body, path))), None)
        notes = [label.replace("{value}", str(get_path(body, path)[0]))
                 for path, label in self.response.get("notes", {}).items() if any(get_path(body, path))]
        return lines, session, ended, notes


def parse(text):
    try:
        return json.loads(text) if text.strip() else {}
    except json.JSONDecodeError:
        return text


class Run:
    def __init__(self, bot, name):
        if not re.fullmatch(r"[\w.-]+", name):
            fail("run names may only use letters, digits, '.', '_' and '-'")
        folder = os.path.join(bot.dir, "transcripts")
        os.makedirs(folder, exist_ok=True)
        self.log_path = os.path.join(folder, name + ".jsonl")
        self.state_path = os.path.join(folder, name + ".state.json")
        self.name = name
        self.state = json.load(open(self.state_path)) if os.path.exists(self.state_path) else None

    def save(self):
        with open(self.state_path, "w") as f:
            json.dump(self.state, f, indent=2)

    def log(self, entry):
        entry = {"at": dt.datetime.now().isoformat(timespec="seconds"), **entry}
        with open(self.log_path, "a", encoding="utf-8") as f:
            f.write(json.dumps(entry) + "\n")

    def ctx(self, message=""):
        s = self.state
        return {"run": self.name, "caller": s["caller"], "session": s["session"] or "",
                "message": message, "history": s["history"], "turn": s["turns"]}


def bot_turn(bot, run, event, message=""):
    body, err, secs = bot.send(event, run.ctx(message))
    lines, session, ended, notes = bot.read(body)
    if session:
        run.state["session"] = session
    if lines:
        run.state["history"].append({"role": "assistant", "content": " ".join(lines)})
    if ended:
        run.state["over"] = ended
    run.log({"role": "bot", "event": event, "lines": lines, "ended": ended, "notes": notes,
             "error": err, "secs": round(secs, 2), "raw": body})
    run.save()
    for line in lines:
        print("BOT:", line)
    if err:
        print(f"[ERROR] {err}. Stop and report this; don't keep talking.")
    if not lines and not err and not ended:
        print("[no reply from the bot]")
    status = [*notes]
    if ended:
        status.append(f"{ended} - the conversation is over, run end")
    elif run.state["turns"] >= bot.max_turns:
        status.append(f"turn cap ({bot.max_turns}) reached - wrap up and run end")
    print(f"[{secs:.1f}s] " + ("; ".join(status) if status else "waiting for the caller"))


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("-c", "--config", default=os.environ.get("CONVERSE_CONFIG", "bot.json"))
    ap.add_argument("command", choices=["start", "say", "end", "show"])
    ap.add_argument("run")
    ap.add_argument("text", nargs="?", default="")
    ap.add_argument("--overwrite", action="store_true", help="start: replace an earlier run's transcript")
    args = ap.parse_args()

    bot = Bot(args.config)
    run = Run(bot, args.run)

    if args.command == "start":
        if run.state and not run.state.get("closed"):
            fail(f"{args.run} is already open; run end first, or use a new run name")
        if run.state and not args.overwrite:
            fail(f"{args.run} already has a transcript; use a new run name, or --overwrite to replace it")
        open(run.log_path, "w").close()
        run.state = {"caller": args.text or args.run, "session": None, "history": [],
                     "turns": 0, "over": None, "closed": False}
        if not bot.has("start"):
            run.state["session"] = uuid.uuid4().hex
            run.save()
            run.log({"role": "system", "event": "start"})
            print("[conversation open - say the first line]")
            return
        run.log({"role": "system", "event": "start"})
        bot_turn(bot, run, "start")
        return

    if not run.state:
        fail(f"no conversation called {args.run}; run start first")

    if args.command == "show":
        for m in run.state["history"]:
            print(("CALLER: " if m["role"] == "user" else "BOT: ") + m["content"])
        return

    if run.state.get("closed"):
        fail(f"{args.run} is already ended")

    if args.command == "say":
        if run.state["over"]:
            fail(f"the conversation is over ({run.state['over']}); run end", 2)
        if run.state["turns"] >= bot.max_turns:
            fail(f"turn cap ({bot.max_turns}) reached; run end", 2)
        if not args.text.strip():
            fail('nothing to say; usage: say <run> "<message>"')
        run.state["turns"] += 1
        run.state["history"].append({"role": "user", "content": args.text})
        run.log({"role": "caller", "text": args.text})
        bot_turn(bot, run, "say", args.text)
        return

    # end
    if bot.has("end") and run.state["session"]:
        _, err, _ = bot.send("end", run.ctx())
        if err:
            print(f"[end request failed: {err}]")
    run.state["closed"] = True
    run.save()
    run.log({"role": "system", "event": "end"})
    print("conversation ended")


if __name__ == "__main__":
    main()
