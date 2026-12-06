import type { ReactNode } from "react";

/**
 * Light markdown for chat turns: bold, italic, code, links, paragraphs,
 * line breaks, and simple lists. Not a full Markdown engine — enough that
 * bot replies with **emphasis** read as chat, not source.
 */
export function ChatText({
  text,
  className = "text-sm leading-relaxed text-ink",
}: {
  text: string;
  className?: string;
}) {
  const blocks = splitBlocks(text);
  if (blocks.length === 0) {
    return <p className={className} />;
  }

  return (
    <div className={`space-y-2 ${className}`}>
      {blocks.map((block, i) => (
        <Block key={i} block={block} />
      ))}
    </div>
  );
}

type Block =
  | { kind: "p"; lines: string[] }
  | { kind: "ul"; items: string[] }
  | { kind: "ol"; items: string[] };

function Block({ block }: { block: Block }) {
  if (block.kind === "ul") {
    return (
      <ul className="list-disc space-y-1 pl-5">
        {block.items.map((item, i) => (
          <li key={i}>{inline(item)}</li>
        ))}
      </ul>
    );
  }
  if (block.kind === "ol") {
    return (
      <ol className="list-decimal space-y-1 pl-5">
        {block.items.map((item, i) => (
          <li key={i}>{inline(item)}</li>
        ))}
      </ol>
    );
  }
  return (
    <p>
      {block.lines.map((line, i) => (
        <span key={i}>
          {i > 0 ? <br /> : null}
          {inline(line)}
        </span>
      ))}
    </p>
  );
}

function splitBlocks(text: string): Block[] {
  const raw = text.replace(/\r\n/g, "\n").trimEnd();
  if (!raw.trim()) return [];

  const chunks = raw.split(/\n{2,}/);
  const blocks: Block[] = [];

  for (const chunk of chunks) {
    const lines = chunk.split("\n");
    if (lines.every((l) => /^[-*•]\s+/.test(l.trim()) || l.trim() === "")) {
      const items = lines
        .map((l) => l.trim())
        .filter(Boolean)
        .map((l) => l.replace(/^[-*•]\s+/, ""));
      if (items.length) blocks.push({ kind: "ul", items });
      continue;
    }
    if (lines.every((l) => /^\d+[.)]\s+/.test(l.trim()) || l.trim() === "")) {
      const items = lines
        .map((l) => l.trim())
        .filter(Boolean)
        .map((l) => l.replace(/^\d+[.)]\s+/, ""));
      if (items.length) blocks.push({ kind: "ol", items });
      continue;
    }
    blocks.push({ kind: "p", lines });
  }

  return blocks;
}

/** Inline: code, bold, italic, links — left-to-right, non-overlapping. */
function inline(text: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  const re =
    /(`[^`]+`)|(\*\*[^*]+\*\*)|(__[^_]+__)|(\*[^*]+\*)|(_[^_]+_)|(\[[^\]]+\]\([^)\s]+\))/g;
  let last = 0;
  let m: RegExpExecArray | null;
  let key = 0;

  while ((m = re.exec(text)) !== null) {
    if (m.index > last) {
      nodes.push(text.slice(last, m.index));
    }
    const [full, code, boldA, boldB, italA, italB, link] = m;
    if (code) {
      nodes.push(
        <code
          key={key++}
          className="rounded-sm bg-paper-sunk px-1 py-0.5 font-mono text-[12px] text-ink"
        >
          {code.slice(1, -1)}
        </code>,
      );
    } else if (boldA || boldB) {
      const inner = (boldA ?? boldB).slice(2, -2);
      nodes.push(
        <strong key={key++} className="font-medium text-ink">
          {inner}
        </strong>,
      );
    } else if (italA || italB) {
      const inner = (italA ?? italB).slice(1, -1);
      nodes.push(
        <em key={key++} className="italic">
          {inner}
        </em>,
      );
    } else if (link) {
      const lm = link.match(/^\[([^\]]+)\]\(([^)\s]+)\)$/);
      if (lm) {
        nodes.push(
          <a
            key={key++}
            href={lm[2]}
            target="_blank"
            rel="noopener noreferrer"
            className="text-ink underline decoration-line underline-offset-2 hover:text-accent"
          >
            {lm[1]}
          </a>,
        );
      } else {
        nodes.push(full);
      }
    } else {
      nodes.push(full);
    }
    last = m.index + full.length;
  }

  if (last < text.length) {
    nodes.push(text.slice(last));
  }

  return nodes;
}
