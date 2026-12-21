"use client";

import { GraduationCap, Keyboard, Network, Users } from "lucide-react";
import EditorReplica from "./EditorReplica";
import { Reveal, useGlow } from "./ui";

const CASES = [
  {
    icon: GraduationCap,
    title: "Students & teachers",
    body: "Teach in a live room and watch notes appear as they happen. Type or write your lesson notes, then export them as a PDF for your class.",
  },
  {
    icon: Network,
    title: "Developers & designers",
    body: "Sketch system design diagrams and flowcharts with shapes, sticky connectors and labels — then export them as PDF or SVG for your docs.",
  },
  {
    icon: Users,
    title: "Teams & projects",
    body: "Open a live room for sprint planning or project discussion. Everyone writes on the same page in real time, each from their own computer.",
  },
  {
    icon: Keyboard,
    title: "No pen tablet?",
    body: "Everything works with a plain keyboard and mouse: typed notes and checklists, shape-based diagrams, pasted pictures, and clean PDF export.",
  },
];

function UseCaseCard({ icon: Icon, title, body }: { icon: typeof Keyboard; title: string; body: string }) {
  const ref = useGlow<HTMLDivElement>();
  return (
    <div ref={ref} className="card glow uc-card" style={{ padding: 26 }}>
      <div
        style={{
          width: 44, height: 44, borderRadius: 12, display: "grid", placeItems: "center",
          background: "rgba(139, 92, 246, .14)", border: "1px solid var(--line-2)", marginBottom: 18,
        }}
      >
        <Icon size={22} style={{ color: "var(--violet-2)" }} />
      </div>
      <h3 style={{ margin: 0, fontSize: 19 }}>{title}</h3>
      <p style={{ color: "var(--muted)", fontSize: 14.5, margin: "10px 0 0", lineHeight: 1.6 }}>{body}</p>
    </div>
  );
}

export default function UseCases() {
  return (
    <section id="use-cases" className="section">
      <div className="wrap">
        <Reveal>
          <span className="eyebrow">Use cases</span>
          <h2 className="h2">One canvas. Whatever you&apos;re working on.</h2>
          <p className="lead">
            dot! isn&apos;t only for pen lovers. Notes, diagrams, PDFs and live sessions — pick what you need and start in seconds.
          </p>
        </Reveal>

        <div className="uc-grid" style={{ marginTop: 40 }}>
          {CASES.map((c, i) => (
            <Reveal key={c.title} delay={i * 0.07} style={{ height: "100%" }}>
              <UseCaseCard {...c} />
            </Reveal>
          ))}
        </div>

        <Reveal delay={0.15} className="card" style={{ marginTop: 18, padding: 30 }}>
          <div style={{ display: "flex", gap: 22, alignItems: "flex-start", flexWrap: "wrap" }}>
            <div
              style={{
                width: 52, height: 52, borderRadius: 14, display: "grid", placeItems: "center", flex: "none",
                background: "var(--grad)",
              }}
            >
              <Keyboard size={26} color="#fff" />
            </div>
            <div style={{ flex: 1, minWidth: 260 }}>
              <h3 style={{ margin: 0, fontSize: 22 }}>No pen tablet? No problem.</h3>
              <p style={{ color: "var(--muted)", fontSize: 15, margin: "10px 0 0", lineHeight: 1.65, maxWidth: 720 }}>
                dot! started as a handwriting app, but you never need a stylus. Type notes with the Text tool, build diagrams from
                shapes, paste screenshots, and export clean PDFs — all offline, free, and no account needed. If you can use a keyboard
                and a mouse, you can use dot!.
              </p>
            </div>
          </div>
        </Reveal>

        <Reveal style={{ marginTop: 56, textAlign: "center" }}>
          <h3 style={{ margin: 0, fontSize: 26 }}>Don&apos;t just watch — try it live.</h3>
          <p className="lead" style={{ margin: "10px auto 0" }}>
            This is a live replica of dot! running right in your browser.
          </p>
        </Reveal>
        <Reveal delay={0.1} style={{ marginTop: 32 }}>
          <EditorReplica />
          <p style={{ textAlign: "center", color: "var(--muted)", fontSize: 14, marginTop: 22, display: "flex", gap: 8, justifyContent: "center", alignItems: "center", flexWrap: "wrap" }}>
            Write on it, press <kbd>F</kbd> for focus mode, <kbd>1</kbd>–<kbd>9</kbd> to switch pens, <kbd>E</kbd> to erase.
          </p>
        </Reveal>
      </div>
      <style>{`
        .uc-grid { display: grid; grid-template-columns: repeat(2, minmax(0,1fr)); gap: 18px; }
        .uc-card { height: 100%; }
        @media (max-width: 760px) { .uc-grid { grid-template-columns: minmax(0,1fr); } }
      `}</style>
    </section>
  );
}
