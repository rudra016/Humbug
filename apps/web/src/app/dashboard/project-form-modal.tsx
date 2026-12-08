"use client";

import {
  useEffect,
  useRef,
  useState,
  useActionState,
  type ComponentProps,
  type ReactNode,
} from "react";
import { ChevronDown } from "lucide-react";
import { createProject, updateProject, type ProjectFormState } from "./actions";
import {
  authDraftFromConfig,
  defaultAuthDraft,
  type AuthDraft,
  type AuthMode,
} from "@/lib/bot-auth";
import {
  defaultResponseDraft,
  responseDraftFromConfig,
  type PathLabelRow,
  type ResponseDraft,
} from "@/lib/bot-response";
import {
  REQUEST_PRESETS,
  defaultRequestDraft,
  presetJson,
  previewRequestBody,
  requestDraftFromConfig,
  type RequestDraft,
} from "@/lib/bot-request";
import { Select } from "@/components/select";

const initial: ProjectFormState = {};

type BotAdapter = "http" | "chat_completions" | "websocket" | "command";

type Mode =
  | { kind: "create" }
  | {
      kind: "edit";
      slug: string;
      name: string;
      url: string;
      adapter: BotAdapter;
      botConfig: Record<string, unknown>;
      /** Secret names already stored (values never shown). */
      setSecrets: string[];
      canManageSecrets: boolean;
    };

export function ProjectFormModal({
  mode,
  trigger,
  title,
  description,
  submitLabel,
  pendingLabel,
}: {
  mode: Mode;
  trigger: (open: () => void) => ReactNode;
  title: string;
  description: string;
  submitLabel: string;
  pendingLabel: string;
}) {
  const [open, setOpen] = useState(false);
  const dialogRef = useRef<HTMLDialogElement>(null);
  const action = mode.kind === "create" ? createProject : updateProject;
  const [state, formAction, pending] = useActionState(action, initial);
  const [auth, setAuth] = useState<AuthDraft>(() =>
    mode.kind === "edit" ? authDraftFromConfig(mode.botConfig) : defaultAuthDraft(),
  );
  const [response, setResponse] = useState<ResponseDraft>(() =>
    mode.kind === "edit"
      ? responseDraftFromConfig(mode.botConfig)
      : defaultResponseDraft(),
  );
  const [request, setRequest] = useState<RequestDraft>(() =>
    mode.kind === "edit"
      ? requestDraftFromConfig(mode.botConfig)
      : defaultRequestDraft(),
  );
  const [adapter, setAdapter] = useState<BotAdapter>(() =>
    mode.kind === "edit" ? mode.adapter : "http",
  );

  useEffect(() => {
    const el = dialogRef.current;
    if (!el) return;
    if (open && !el.open) el.showModal();
    if (!open && el.open) el.close();
  }, [open]);

  useEffect(() => {
    const el = dialogRef.current;
    if (!el) return;
    function onClose() {
      setOpen(false);
    }
    el.addEventListener("close", onClose);
    return () => el.removeEventListener("close", onClose);
  }, []);

  function openModal() {
    if (mode.kind === "edit") {
      setAuth(authDraftFromConfig(mode.botConfig));
      setResponse(responseDraftFromConfig(mode.botConfig));
      setRequest(requestDraftFromConfig(mode.botConfig));
      setAdapter(mode.adapter);
    } else {
      setAuth(defaultAuthDraft());
      setResponse(defaultResponseDraft());
      setRequest(defaultRequestDraft());
      setAdapter("http");
    }
    setOpen(true);
  }

  const defaults =
    mode.kind === "edit"
      ? {
          name: state.values?.name ?? mode.name,
          url: state.values?.url ?? mode.url,
        }
      : {
          name: state.values?.name,
          url: state.values?.url,
        };

  const urlLabel =
    adapter === "command"
      ? "Command"
      : adapter === "websocket"
        ? "WebSocket URL"
        : "Bot endpoint URL";
  const urlPlaceholder =
    adapter === "command"
      ? "python bot.py"
      : adapter === "websocket"
        ? "ws://127.0.0.1:9999/chat/ws"
        : "https://example.com/chat";
  const idPrefix = mode.kind === "edit" ? `edit-${mode.slug}` : "create";
  // Edit skips auth for the local command adapter.
  const showAuth = adapter !== "command";
  const setSecrets = mode.kind === "edit" ? mode.setSecrets : [];
  // Creator is an owner/admin of the new project; edit respects canManageSecrets.
  const canManageSecrets = mode.kind === "create" ? true : mode.canManageSecrets;
  const canPickAdapter = mode.kind === "create" || mode.adapter !== "command";

  return (
    <>
      {trigger(openModal)}

      <dialog
        ref={dialogRef}
        className="fixed left-1/2 top-1/2 m-0 max-h-[min(90vh,52rem)] w-[calc(100%-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-card border border-line bg-card p-0 text-ink shadow-hairline backdrop:bg-ink/20"
        onClick={(e) => {
          if (e.target === dialogRef.current) setOpen(false);
        }}
      >
        <form action={formAction} className="p-5">
          {mode.kind === "edit" ? (
            <input type="hidden" name="slug" value={mode.slug} />
          ) : null}
          <input type="hidden" name="adapter" value={adapter} />

          <h2 className="font-display text-xl font-semibold tracking-tight">{title}</h2>
          <p className="mt-2 text-sm text-ink-2">{description}</p>

          <div className="mt-5 space-y-4">
            <Field
              idPrefix={idPrefix}
              label="Name"
              name="name"
              placeholder="Support Bot (EU)"
              defaultValue={defaults.name}
              error={state.fields?.name}
              autoComplete="off"
              autoFocus
            />

            {canPickAdapter ? (
              <div>
                <p className="text-sm font-medium text-ink">Connection</p>
                <div className="mt-1.5 flex flex-wrap gap-1.5" role="radiogroup" aria-label="Connection">
                  {(
                    [
                      { id: "http" as const, label: "HTTP" },
                      { id: "websocket" as const, label: "WebSocket" },
                      ...(mode.kind === "edit" && mode.adapter === "chat_completions"
                        ? [{ id: "chat_completions" as const, label: "Chat completions" }]
                        : []),
                    ] as { id: BotAdapter; label: string }[]
                  ).map((m) => (
                    <button
                      key={m.id}
                      type="button"
                      role="radio"
                      aria-checked={adapter === m.id}
                      onClick={() => setAdapter(m.id)}
                      className={`rounded-control px-3 py-1.5 text-sm ${
                        adapter === m.id
                          ? "bg-ink text-paper"
                          : "border border-line bg-paper text-ink-2 hover:bg-paper-sunk hover:text-ink"
                      }`}
                    >
                      {m.label}
                    </button>
                  ))}
                </div>
              </div>
            ) : null}

            <Field
              idPrefix={idPrefix}
              label={urlLabel}
              name="url"
              placeholder={urlPlaceholder}
              defaultValue={defaults.url}
              error={state.fields?.url}
              inputMode={adapter === "command" ? undefined : "url"}
            />

            {showAuth ? (
              <>
                {setSecrets.map((n) => (
                  <input key={n} type="hidden" name="known_secret" value={n} />
                ))}
                <AuthFields
                  idPrefix={idPrefix}
                  auth={auth}
                  setAuth={setAuth}
                  setSecrets={setSecrets}
                  canManageSecrets={canManageSecrets}
                  error={state.fields?.auth}
                />
                {adapter === "http" ? (
                  <RequestFields
                    idPrefix={idPrefix}
                    request={request}
                    setRequest={setRequest}
                    error={state.fields?.request}
                  />
                ) : null}
                <ResponseFields
                  idPrefix={idPrefix}
                  response={response}
                  setResponse={setResponse}
                  isWebSocket={adapter === "websocket"}
                />
              </>
            ) : null}
          </div>

          {state.error &&
          !state.fields?.name &&
          !state.fields?.url &&
          !state.fields?.auth &&
          !state.fields?.request ? (
            <p className="mt-3 text-sm text-fail" role="alert">
              {state.error}
            </p>
          ) : null}

          <div className="mt-5 flex items-center justify-end gap-2">
            <button
              type="button"
              onClick={() => setOpen(false)}
              className="rounded-control px-3.5 py-2 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={pending}
              className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
            >
              {pending ? pendingLabel : submitLabel}
            </button>
          </div>
        </form>
      </dialog>
    </>
  );
}

function AuthFields({
  idPrefix,
  auth,
  setAuth,
  setSecrets,
  canManageSecrets,
  error,
}: {
  idPrefix: string;
  auth: AuthDraft;
  setAuth: (next: AuthDraft) => void;
  setSecrets: string[];
  canManageSecrets: boolean;
  error?: string;
}) {
  const modes: { id: AuthMode; label: string }[] = [
    { id: "none", label: "None" },
    { id: "header", label: "API key or token" },
    { id: "login", label: "Log in first" },
  ];

  function patch(partial: Partial<AuthDraft>) {
    setAuth({ ...auth, ...partial });
  }

  return (
    <div id="edit-bot-authentication" className="space-y-3 scroll-mt-4">
      <input type="hidden" name="auth_mode" value={auth.mode} />
      <div>
        <p className="text-sm font-medium text-ink">Authentication</p>
        <p className="mt-1 text-[13px] text-ink-2">
          Optional. Use Log in first for bots behind a sign-in (for example
          BuyBuyBaby). Secrets are stored encrypted as{" "}
          <span className="font-mono text-[12px]">${"{NAME}"}</span>; values are
          never shown again.
        </p>
        {!canManageSecrets && auth.mode !== "none" ? (
          <p className="mt-1.5 text-[13px] text-ink-3">
            Only owners and admins can change secret values. You can still edit
            the non-secret fields.
          </p>
        ) : null}
      </div>

      <div className="flex flex-wrap gap-1.5" role="radiogroup" aria-label="Authentication">
        {modes.map((m) => (
          <button
            key={m.id}
            type="button"
            role="radio"
            aria-checked={auth.mode === m.id}
            onClick={() => patch({ mode: m.id })}
            className={`rounded-control px-3 py-1.5 text-sm ${
              auth.mode === m.id
                ? "bg-accent font-medium text-accent-ink"
                : "border border-line bg-paper text-ink-2 hover:bg-paper-sunk hover:text-ink"
            }`}
          >
            {m.label}
          </button>
        ))}
      </div>

      {auth.mode === "header" ? (
        <div className="space-y-3 rounded-control border border-line bg-paper px-3 py-3">
          <Field
            idPrefix={idPrefix}
            label="Header name"
            name="auth_header_name"
            value={auth.headerName}
            onChange={(e) => patch({ headerName: e.target.value })}
            placeholder="Authorization"
          />
          <div>
            <label
              htmlFor={`project-${idPrefix}-auth_header_prefix`}
              className="block text-sm font-medium text-ink"
            >
              Value prefix
            </label>
            <div className="mt-1.5">
              <Select
                id={`project-${idPrefix}-auth_header_prefix`}
                name="auth_header_prefix"
                value={auth.headerPrefix}
                onChange={(v) => patch({ headerPrefix: v })}
                className="bg-card"
                options={[
                  { value: "Bearer ", label: "Bearer (then the secret)" },
                  { value: "", label: "Secret only" },
                ]}
              />
            </div>
          </div>
          <Field
            idPrefix={idPrefix}
            label="Secret name"
            name="auth_secret_name"
            value={auth.headerSecretName}
            onChange={(e) => patch({ headerSecretName: e.target.value.toUpperCase() })}
            placeholder="API_TOKEN"
            className="font-mono text-[13px]"
          />
          <SecretValueField
            idPrefix={idPrefix}
            name="auth_secret_value"
            label="Secret value"
            value={auth.headerSecretValue}
            onChange={(v) => patch({ headerSecretValue: v })}
            alreadySet={setSecrets.includes(auth.headerSecretName.trim().toUpperCase())}
            canManage={canManageSecrets}
          />
        </div>
      ) : null}

      {auth.mode === "login" ? (
        <div className="space-y-3 rounded-control border border-line bg-paper px-3 py-3">
          <Field
            idPrefix={idPrefix}
            label="Login URL"
            name="login_url"
            value={auth.loginUrl}
            onChange={(e) => patch({ loginUrl: e.target.value })}
            placeholder="http://127.0.0.1:9999/auth/login"
            inputMode="url"
          />
          <div>
            <p className="text-sm font-medium text-ink">Login body</p>
            <p className="mt-1 text-[13px] text-ink-2">
              Mark a field as a secret to store its value encrypted.
            </p>
            <ul className="mt-2 space-y-3">
              {auth.loginFields.map((field, i) => (
                <li key={i} className="space-y-2 rounded-control border border-line bg-card px-3 py-2.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <input
                      name="login_field_key"
                      value={field.key}
                      onChange={(e) => {
                        const loginFields = [...auth.loginFields];
                        loginFields[i] = { ...field, key: e.target.value };
                        patch({ loginFields });
                      }}
                      placeholder="client_id"
                      aria-label={`Login field ${i + 1} key`}
                      className="min-w-0 flex-1 rounded-control border border-line bg-paper px-2.5 py-1.5 font-mono text-[13px] text-ink outline-none focus:border-line-strong"
                    />
                    <label className="inline-flex items-center gap-1.5 text-[13px] text-ink-2">
                      <input
                        type="checkbox"
                        checked={field.secret}
                        onChange={(e) => {
                          const loginFields = [...auth.loginFields];
                          loginFields[i] = {
                            ...field,
                            secret: e.target.checked,
                            secretName:
                              field.secretName ||
                              field.key.trim().toUpperCase().replace(/[^A-Z0-9]+/g, "_") ||
                              "BOT_SECRET",
                          };
                          patch({ loginFields });
                        }}
                        className="rounded-sm border-line"
                      />
                      Secret
                    </label>
                    <input type="hidden" name="login_field_secret" value={field.secret ? "1" : "0"} />
                    <button
                      type="button"
                      onClick={() =>
                        patch({
                          loginFields: auth.loginFields.filter((_, j) => j !== i),
                        })
                      }
                      className="text-[13px] text-ink-3 hover:text-fail"
                    >
                      Remove
                    </button>
                  </div>
                  {field.secret ? (
                    <>
                      <input
                        name="login_field_secret_name"
                        value={field.secretName}
                        onChange={(e) => {
                          const loginFields = [...auth.loginFields];
                          loginFields[i] = {
                            ...field,
                            secretName: e.target.value.toUpperCase(),
                          };
                          patch({ loginFields });
                        }}
                        placeholder="SHOP_CLIENT_SECRET"
                        aria-label={`Secret name for ${field.key || "field"}`}
                        className="w-full rounded-control border border-line bg-paper px-2.5 py-1.5 font-mono text-[13px] text-ink outline-none focus:border-line-strong"
                      />
                      <SecretValueField
                        idPrefix={`${idPrefix}-lf-${i}`}
                        name="login_field_value"
                        label="Secret value"
                        value={field.value}
                        onChange={(v) => {
                          const loginFields = [...auth.loginFields];
                          loginFields[i] = { ...field, value: v };
                          patch({ loginFields });
                        }}
                        alreadySet={setSecrets.includes(field.secretName.trim().toUpperCase())}
                        canManage={canManageSecrets}
                      />
                    </>
                  ) : (
                    <>
                      <input type="hidden" name="login_field_secret_name" value="" />
                      <input
                        name="login_field_value"
                        value={field.value}
                        onChange={(e) => {
                          const loginFields = [...auth.loginFields];
                          loginFields[i] = { ...field, value: e.target.value };
                          patch({ loginFields });
                        }}
                        placeholder="buybuybaby-humbug"
                        aria-label={`Value for ${field.key || "field"}`}
                        className="w-full rounded-control border border-line bg-paper px-2.5 py-1.5 text-sm text-ink outline-none focus:border-line-strong"
                      />
                    </>
                  )}
                </li>
              ))}
            </ul>
            <button
              type="button"
              onClick={() =>
                patch({
                  loginFields: [
                    ...auth.loginFields,
                    { key: "", value: "", secret: false, secretName: "" },
                  ],
                })
              }
              className="mt-2 text-sm text-ink-2 hover:text-ink"
            >
              Add field
            </button>
          </div>
          <Field
            idPrefix={idPrefix}
            label="Token path in login reply"
            name="login_token_path"
            value={auth.tokenPath}
            onChange={(e) => patch({ tokenPath: e.target.value })}
            placeholder="access_token (blank for cookie only)"
          />
          <Field
            idPrefix={idPrefix}
            label="Expires-in path"
            name="login_expires_in"
            value={auth.expiresInPath}
            onChange={(e) => patch({ expiresInPath: e.target.value })}
            placeholder="expires_in (optional)"
          />
          <Field
            idPrefix={idPrefix}
            label="Token header name"
            name="login_token_header"
            value={auth.tokenHeaderName}
            onChange={(e) => patch({ tokenHeaderName: e.target.value })}
            placeholder="Authorization"
          />
          <Field
            idPrefix={idPrefix}
            label="Token header value"
            name="login_token_template"
            value={auth.tokenHeaderTemplate}
            onChange={(e) => patch({ tokenHeaderTemplate: e.target.value })}
            placeholder="Bearer {{token}}"
            className="font-mono text-[13px]"
          />
        </div>
      ) : null}

      {/* Keep hidden fields when mode is none so the server always sees auth_mode. */}
      {auth.mode === "none" ? (
        <>
          <input type="hidden" name="auth_header_name" value="" />
          <input type="hidden" name="auth_secret_name" value="" />
          <input type="hidden" name="auth_secret_value" value="" />
          <input type="hidden" name="auth_header_prefix" value="" />
          <input type="hidden" name="login_url" value="" />
          <input type="hidden" name="login_token_path" value="" />
          <input type="hidden" name="login_expires_in" value="" />
          <input type="hidden" name="login_token_header" value="" />
          <input type="hidden" name="login_token_template" value="" />
        </>
      ) : null}

      {error ? (
        <p className="text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

function RequestFields({
  idPrefix,
  request,
  setRequest,
  error,
}: {
  idPrefix: string;
  request: RequestDraft;
  setRequest: (next: RequestDraft) => void;
  error?: string;
}) {
  const [open, setOpen] = useState(Boolean(request.bodyJson.trim()) || Boolean(error));
  const preview = previewRequestBody(request.bodyJson);
  const activePreset = REQUEST_PRESETS.find(
    (p) => presetJson(p).trim() === request.bodyJson.trim(),
  );

  return (
    <div id="edit-bot-request" className="space-y-3 scroll-mt-4">
      <input type="hidden" name="request_section" value="1" />
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
        className="flex w-full items-center gap-2 text-left"
      >
        <div className="min-w-0 flex-1">
          <p className="text-sm font-medium text-ink">Request</p>
          <p className="mt-1 text-[13px] text-ink-2">
            Optional. The JSON body Humbug sends on each turn. Leave blank for
            the default {"{message, history, session}"}.
          </p>
        </div>
        <ChevronDown
          aria-hidden
          className={`size-4 shrink-0 text-ink-3 transition-transform ${open ? "rotate-180" : ""}`}
          strokeWidth={1.75}
        />
      </button>

      {open ? (
        <div className="space-y-3 rounded-control border border-line bg-paper px-3 py-3">
          <div>
            <p className="text-sm font-medium text-ink">Presets</p>
            <div className="mt-1.5 flex flex-wrap gap-1.5" role="group" aria-label="Request presets">
              {REQUEST_PRESETS.map((p) => {
                const active = activePreset?.id === p.id;
                return (
                  <button
                    key={p.id}
                    type="button"
                    onClick={() => setRequest({ bodyJson: presetJson(p) })}
                    className={`rounded-control px-2.5 py-1 text-[13px] ${
                      active
                        ? "bg-ink text-paper"
                        : "border border-line bg-card text-ink-2 hover:bg-paper-sunk hover:text-ink"
                    }`}
                  >
                    {p.label}
                  </button>
                );
              })}
            </div>
          </div>

          <div>
            <label
              htmlFor={`project-${idPrefix}-request_body`}
              className="block text-sm font-medium text-ink"
            >
              Body template
            </label>
            <textarea
              id={`project-${idPrefix}-request_body`}
              name="request_body"
              value={request.bodyJson}
              onChange={(e) => setRequest({ bodyJson: e.target.value })}
              rows={6}
              spellCheck={false}
              placeholder={`{\n  "message": "{{message}}",\n  "history": "{{history}}",\n  "session": "{{session}}"\n}`}
              aria-invalid={error ? true : undefined}
              aria-describedby={error ? `project-${idPrefix}-request_body-error` : undefined}
              className="mt-1.5 w-full resize-y rounded-control border border-line bg-card px-3 py-2 font-mono text-[13px] leading-snug text-ink outline-none placeholder:text-ink-3 focus:border-line-strong"
            />
            <p className="mt-1.5 text-[12px] text-ink-3">
              Placeholders: {"{{message}}"}, {"{{history}}"}, {"{{session}}"}, {"{{turn}}"},{" "}
              {"{{caller}}"}. Clear the field to restore the default.
            </p>
            {error ? (
              <p
                id={`project-${idPrefix}-request_body-error`}
                className="mt-1.5 text-sm text-fail"
                role="alert"
              >
                {error}
              </p>
            ) : null}
          </div>

          <div>
            <p className="text-sm font-medium text-ink">Preview</p>
            <p className="mt-1 text-[13px] text-ink-2">
              First turn for “Hi, what can you help me with?”
            </p>
            {preview.ok ? (
              <pre className="mt-1.5 max-h-48 overflow-auto rounded-control border border-line bg-card p-2 font-mono text-[11px] leading-snug text-ink-2 whitespace-pre-wrap break-all">
                {preview.json}
              </pre>
            ) : (
              <p className="mt-1.5 text-sm text-fail" role="alert">
                {preview.error}
              </p>
            )}
          </div>
        </div>
      ) : (
        <input type="hidden" name="request_body" value={request.bodyJson} />
      )}
    </div>
  );
}

function ResponseFields({
  idPrefix,
  response,
  setResponse,
  isWebSocket = false,
}: {
  idPrefix: string;
  response: ResponseDraft;
  setResponse: (next: ResponseDraft) => void;
  isWebSocket?: boolean;
}) {
  const [open, setOpen] = useState(false);
  const [streamOpen, setStreamOpen] = useState(false);

  function patch(partial: Partial<ResponseDraft>) {
    setResponse({ ...response, ...partial });
  }

  function patchStream(partial: Partial<ResponseDraft["stream"]>) {
    patch({ stream: { ...response.stream, ...partial } });
  }

  function updateRow(
    key: "ends" | "notes",
    index: number,
    partial: Partial<PathLabelRow>,
  ) {
    patch({
      [key]: response[key].map((row, i) =>
        i === index ? { ...row, ...partial } : row,
      ),
    });
  }

  function addRow(key: "ends" | "notes") {
    patch({ [key]: [...response[key], { path: "", label: "" }] });
  }

  function removeRow(key: "ends" | "notes", index: number) {
    patch({ [key]: response[key].filter((_, i) => i !== index) });
  }

  const streamHidden = (
    <>
      <input type="hidden" name="response_stream_text" value={response.stream.text} />
      <input type="hidden" name="response_stream_event" value={response.stream.event} />
      <input type="hidden" name="response_stream_done" value={response.stream.done} />
      <input type="hidden" name="response_stream_idle_ms" value={response.stream.idleMs} />
      <input type="hidden" name="response_stream_quiet_ms" value={response.stream.quietMs} />
    </>
  );

  return (
    <div id="edit-bot-response" className="space-y-3 scroll-mt-4">
      <input type="hidden" name="response_section" value="1" />
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
        className="flex w-full items-center gap-2 text-left"
      >
        <div className="min-w-0 flex-1">
          <p className="text-sm font-medium text-ink">Response</p>
          <p className="mt-1 text-[13px] text-ink-2">
            Optional. Where the reply, session and end signals live in the bot&apos;s
            JSON. Leave blank to let Humbug guess.
          </p>
        </div>
        <ChevronDown
          aria-hidden
          className={`size-4 shrink-0 text-ink-3 transition-transform ${open ? "rotate-180" : ""}`}
          strokeWidth={1.75}
        />
      </button>

      {open ? (
        <div className="space-y-3 rounded-control border border-line bg-paper px-3 py-3">
          <Field
            idPrefix={idPrefix}
            label="Reply path"
            name="response_reply"
            value={response.reply}
            onChange={(e) => patch({ reply: e.target.value })}
            placeholder="reply"
            className="font-mono text-[13px]"
          />
          <Field
            idPrefix={idPrefix}
            label="Session path"
            name="response_session"
            value={response.session}
            onChange={(e) => patch({ session: e.target.value })}
            placeholder="session"
            className="font-mono text-[13px]"
          />

          <PathLabelList
            title="End signals"
            hint="When a path is true, the conversation ends with that label."
            pathName="response_end_path"
            labelName="response_end_label"
            pathPlaceholder="handoff"
            labelPlaceholder="handed off"
            rows={response.ends}
            onChange={(i, partial) => updateRow("ends", i, partial)}
            onAdd={() => addRow("ends")}
            onRemove={(i) => removeRow("ends", i)}
          />

          <PathLabelList
            title="Notes"
            hint="Reported without ending. Use {value} in the label to include the field."
            pathName="response_note_path"
            labelName="response_note_label"
            pathPlaceholder="status"
            labelPlaceholder="status {value}"
            rows={response.notes}
            onChange={(i, partial) => updateRow("notes", i, partial)}
            onAdd={() => addRow("notes")}
            onRemove={(i) => removeRow("notes", i)}
          />

          <div className="space-y-2">
            <button
              type="button"
              onClick={() => setStreamOpen((v) => !v)}
              aria-expanded={streamOpen}
              className="flex w-full items-center gap-2 text-left"
            >
              <div className="min-w-0 flex-1">
                <p className="text-sm font-medium text-ink">Streaming</p>
                <p className="mt-1 text-[13px] text-ink-2">
                  {isWebSocket
                    ? "Optional. End a turn on a done frame or after a quiet gap (default 2000 ms)."
                    : "Most streaming bots work without these."}
                </p>
              </div>
              <ChevronDown
                aria-hidden
                className={`size-4 shrink-0 text-ink-3 transition-transform ${streamOpen ? "rotate-180" : ""}`}
                strokeWidth={1.75}
              />
            </button>
            {streamOpen ? (
              <div className="space-y-3 rounded-control border border-line bg-card px-3 py-3">
                {isWebSocket ? (
                  <>
                    <Field
                      idPrefix={idPrefix}
                      label="Done marker"
                      name="response_stream_done"
                      value={response.stream.done}
                      onChange={(e) => patchStream({ done: e.target.value })}
                      placeholder="type=done"
                      className="font-mono text-[13px]"
                    />
                    <Field
                      idPrefix={idPrefix}
                      label="Quiet gap (ms)"
                      name="response_stream_quiet_ms"
                      value={response.stream.quietMs}
                      onChange={(e) => patchStream({ quietMs: e.target.value })}
                      placeholder="2000"
                      inputMode="numeric"
                      className="font-mono text-[13px]"
                    />
                    <input type="hidden" name="response_stream_text" value={response.stream.text} />
                    <input type="hidden" name="response_stream_event" value={response.stream.event} />
                    <input type="hidden" name="response_stream_idle_ms" value={response.stream.idleMs} />
                  </>
                ) : (
                  <>
                    <Field
                      idPrefix={idPrefix}
                      label="Text path per event"
                      name="response_stream_text"
                      value={response.stream.text}
                      onChange={(e) => patchStream({ text: e.target.value })}
                      placeholder="choices[0].delta.content"
                      className="font-mono text-[13px]"
                    />
                    <Field
                      idPrefix={idPrefix}
                      label="Event name"
                      name="response_stream_event"
                      value={response.stream.event}
                      onChange={(e) => patchStream({ event: e.target.value })}
                      placeholder="message"
                      className="font-mono text-[13px]"
                    />
                    <Field
                      idPrefix={idPrefix}
                      label="Done marker"
                      name="response_stream_done"
                      value={response.stream.done}
                      onChange={(e) => patchStream({ done: e.target.value })}
                      placeholder="[DONE]"
                      className="font-mono text-[13px]"
                    />
                    <Field
                      idPrefix={idPrefix}
                      label="Idle limit (ms)"
                      name="response_stream_idle_ms"
                      value={response.stream.idleMs}
                      onChange={(e) => patchStream({ idleMs: e.target.value })}
                      placeholder="30000"
                      inputMode="numeric"
                      className="font-mono text-[13px]"
                    />
                    <input type="hidden" name="response_stream_quiet_ms" value={response.stream.quietMs} />
                  </>
                )}
              </div>
            ) : (
              streamHidden
            )}
          </div>
        </div>
      ) : (
        <>
          {/* Keep values in the form while the section is collapsed. */}
          <input type="hidden" name="response_reply" value={response.reply} />
          <input type="hidden" name="response_session" value={response.session} />
          {response.ends.map((row, i) => (
            <span key={`end-h-${i}`}>
              <input type="hidden" name="response_end_path" value={row.path} />
              <input type="hidden" name="response_end_label" value={row.label} />
            </span>
          ))}
          {response.notes.map((row, i) => (
            <span key={`note-h-${i}`}>
              <input type="hidden" name="response_note_path" value={row.path} />
              <input type="hidden" name="response_note_label" value={row.label} />
            </span>
          ))}
          {streamHidden}
        </>
      )}
    </div>
  );
}

function PathLabelList({
  title,
  hint,
  pathName,
  labelName,
  pathPlaceholder,
  labelPlaceholder,
  rows,
  onChange,
  onAdd,
  onRemove,
}: {
  title: string;
  hint: string;
  pathName: string;
  labelName: string;
  pathPlaceholder: string;
  labelPlaceholder: string;
  rows: PathLabelRow[];
  onChange: (index: number, partial: Partial<PathLabelRow>) => void;
  onAdd: () => void;
  onRemove: (index: number) => void;
}) {
  return (
    <div>
      <p className="text-sm font-medium text-ink">{title}</p>
      <p className="mt-1 text-[13px] text-ink-2">{hint}</p>
      {rows.length > 0 ? (
        <ul className="mt-2 space-y-2">
          {rows.map((row, i) => (
            <li
              key={`${pathName}-${i}`}
              className="flex flex-wrap items-center gap-2 rounded-control border border-line bg-card px-2.5 py-2"
            >
              <input
                name={pathName}
                value={row.path}
                onChange={(e) => onChange(i, { path: e.target.value })}
                placeholder={pathPlaceholder}
                aria-label={`${title} path`}
                className="min-w-0 flex-1 rounded-control border border-line bg-paper px-2.5 py-1.5 font-mono text-[13px] text-ink outline-none focus:border-line-strong"
              />
              <input
                name={labelName}
                value={row.label}
                onChange={(e) => onChange(i, { label: e.target.value })}
                placeholder={labelPlaceholder}
                aria-label={`${title} label`}
                className="min-w-0 flex-1 rounded-control border border-line bg-paper px-2.5 py-1.5 text-sm text-ink outline-none focus:border-line-strong"
              />
              <button
                type="button"
                onClick={() => onRemove(i)}
                className="rounded-control px-2 py-1.5 text-[13px] text-ink-2 hover:bg-paper-sunk hover:text-ink"
              >
                Remove
              </button>
            </li>
          ))}
        </ul>
      ) : null}
      <button
        type="button"
        onClick={onAdd}
        className="mt-2 text-[13px] text-ink-2 underline-offset-2 hover:text-ink hover:underline"
      >
        Add {title.toLowerCase().replace(/s$/, "")}
      </button>
    </div>
  );
}

function SecretValueField({
  idPrefix,
  name,
  label,
  value,
  onChange,
  alreadySet,
  canManage,
}: {
  idPrefix: string;
  name: string;
  label: string;
  value: string;
  onChange: (v: string) => void;
  alreadySet: boolean;
  canManage: boolean;
}) {
  const id = `project-${idPrefix}-${name}-${label.replace(/\s+/g, "-").toLowerCase()}`;
  return (
    <div>
      <label htmlFor={id} className="block text-sm font-medium text-ink">
        {label}
        {alreadySet ? (
          <span className="ml-2 rounded-control bg-paper-sunk px-1.5 py-0.5 text-[12px] font-medium text-pass">
            Set
          </span>
        ) : (
          <span className="ml-2 rounded-control bg-paper-sunk px-1.5 py-0.5 text-[12px] font-medium text-ink-3">
            Not set
          </span>
        )}
      </label>
      <input
        id={id}
        name={name}
        type="password"
        autoComplete="new-password"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        disabled={!canManage}
        placeholder={alreadySet ? "Leave blank to keep" : "Paste once"}
        className="mt-1.5 w-full rounded-control border border-line bg-card px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong disabled:opacity-60"
      />
    </div>
  );
}

function Field({
  idPrefix,
  label,
  name,
  error,
  className,
  ...input
}: {
  idPrefix: string;
  label: string;
  name: string;
  error?: string;
  className?: string;
} & Omit<ComponentProps<"input">, "id" | "name" | "className">) {
  const id = `project-${idPrefix}-${name}`;
  return (
    <div>
      <label htmlFor={id} className="block text-sm font-medium text-ink">
        {label}
      </label>
      <input
        {...input}
        id={id}
        name={name}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        className={`mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong ${className ?? ""}`}
      />
      {error ? (
        <p id={`${id}-error`} className="mt-1.5 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}
