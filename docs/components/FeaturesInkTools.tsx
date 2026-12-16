"use client";

import { AnimatePresence, motion, useInView, useMotionValue, useTransform } from "motion/react";
import { useEffect, useRef, useState } from "react";
import { Eraser, Highlighter, Lock, PaintBucket, Pipette, RotateCw, Star } from "lucide-react";
import { curve, drawStroke, INK, PENS, type PenId } from "@/lib/ink";
import { Card, CardHead } from "./FeatureShell";

// ---- 1. Nine pens, drawn by the same ink engine as the editor ----
const PEN_COLORS: Record<PenId, string> = {
  ballpoint: INK.blue,
  fountain: INK.black,
  fineliner: INK.teal,
  calligraphy: INK.violet,
  brush: INK.red,
  marker: INK.orange,
  signature: "#1e3a8a",
  rainbow: "#000",
  glitter: INK.gold,
  highlighter: "#fde047",
};

function PenRow({ id, name, i, hover }: { id: PenId; name: string; i: number; hover: boolean }) {
  const ref = useRef<HTMLCanvasElement>(null);
  const inView = useInView(ref, { once: true });
  useEffect(() => {
    const c = ref.current;
    if (!c || !inView) return;
    const dpr = window.devicePixelRatio || 1;
    const W = 230,
      H = 38;
    c.width = W * dpr;
    c.height = H * dpr;
    const ctx = c.getContext("2d")!;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    const pts = curve(
      [
        [8, 25],
        [50, 9],
        [92, 29],
        [140, 11],
        [186, 27],
        [222, 15],
      ],
      14,
      0.4,
      i + 3,
    );
    let k = 2;
    let raf = 0;
    const step = () => {
      ctx.clearRect(0, 0, W, H);
      drawStroke(ctx, {
        pen: id,
        color: PEN_COLORS[id],
        points: pts.slice(0, k),
        scale: id === "highlighter" ? 0.9 : 1,
        seed: i * 99 + 1,
      });
      k += 3;
      if (k <= pts.length + 2) raf = requestAnimationFrame(step);
    };
    const t = setTimeout(() => (raf = requestAnimationFrame(step)), i * 90);
    return () => {
      clearTimeout(t);
      cancelAnimationFrame(raf);
    };
  }, [id, i, inView, hover]);

  return (
    <div style={{ display: "flex", alignItems: "center", gap: 14, padding: "5px 10px", borderRadius: 10, background: "#fbfbf9" }}>
      <span style={{ width: 88, fontSize: 12.5, color: "#3f3f46", fontWeight: 600 }}>{name}</span>
      <canvas ref={ref} style={{ width: 230, height: 34, maxWidth: "calc(100% - 102px)" }} />
    </div>
  );
}

export function PensCard() {
  const [hover, setHover] = useState(false);
  return (
    <Card span={2}>
      <div style={{ display: "grid", gridTemplateColumns: "minmax(0,1fr) minmax(0,1.15fr)", gap: 24, alignItems: "center" }} className="stack-sm">
        <CardHead
          kicker="Nine pens"
          title="Every nib you'd want, with real pressure."
          body="Fountain, ballpoint, brush, calligraphy, fineliner, marker, a speed-sensitive signature pen, rainbow, glitter and highlighter. Hover to ink them again."
        />
        <div
          onMouseEnter={() => setHover((h) => !h)}
          style={{ display: "grid", gap: 5, padding: 11, borderRadius: 14, background: "#ececea", boxShadow: "inset 0 0 0 1px rgba(0,0,0,.06)", cursor: "pointer" }}
        >
          {PENS.map((p, i) => (
            <PenRow key={p.id} id={p.id} name={p.name} i={i} hover={hover} />
          ))}
        </div>
      </div>
    </Card>
  );
}

// ---- 2. Stylus pressure feel, stabiliser, taper & 4 line styles ----
const FEEL_MODES = [
  { label: "Firm", sens: 22, smooth: 70, taper: true, w: [2.5, 4.2, 2.5], curve: "M 10 72 Q 56 64, 100 14" },
  { label: "Medium", sens: 60, smooth: 45, taper: true, w: [2, 6.2, 2], curve: "M 10 72 Q 48 54, 100 14" },
  { label: "Light touch", sens: 88, smooth: 25, taper: false, w: [3.2, 8, 3.2], curve: "M 10 72 Q 26 30, 100 14" },
];
const LINE_STYLES = [
  { name: "Solid", dash: undefined },
  { name: "Dashed", dash: "9 6" },
  { name: "Dotted", dash: "2 6" },
  { name: "Dash-dot", dash: "10 5 2 5" },
];

export function PressureFeelCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [mode, setMode] = useState(1);
  const [lineIdx, setLineIdx] = useState(0);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => {
      setMode((m) => (m + 1) % FEEL_MODES.length);
      setLineIdx((l) => (l + 1) % LINE_STYLES.length);
    }, 2300);
    return () => clearInterval(t);
  }, [inView]);

  const cur = FEEL_MODES[mode];

  return (
    <Card>
      <CardHead
        kicker="Stylus, feel & line styles"
        title="Pressure, stabiliser, taper & dashed ink."
        body="Tune pressure sensitivity (Firm / Medium / Light touch), stabiliser %, tapered ends, dot or crosshair pointer, and Solid, Dashed, Dotted or Dash-dot ink."
      />
      <div ref={ref} style={{ marginTop: 18, padding: 13, borderRadius: 14, background: "#202127", border: "1px solid var(--line)", display: "grid", gap: 10 }}>
        <div style={{ display: "flex", gap: 5 }}>
          {FEEL_MODES.map((m, i) => (
            <button
              key={m.label}
              onClick={() => setMode(i)}
              style={{
                flex: 1,
                fontSize: 11.5,
                fontWeight: 600,
                padding: "5px 4px",
                borderRadius: 8,
                background: mode === i ? "rgba(139,92,246,.24)" : "#16171c",
                color: mode === i ? "#e9d5ff" : "var(--muted)",
                border: mode === i ? "1px solid rgba(139,92,246,.55)" : "1px solid transparent",
              }}
            >
              {m.label}
            </button>
          ))}
        </div>

        <div style={{ display: "grid", gridTemplateColumns: "92px 1fr", gap: 10, alignItems: "center" }}>
          <svg viewBox="0 0 110 84" style={{ width: 92, height: 74, borderRadius: 9, background: "#14151a", border: "1px solid rgba(255,255,255,.06)" }}>
            <line x1="10" y1="72" x2="100" y2="14" stroke="rgba(255,255,255,.1)" strokeDasharray="3 3" />
            <motion.path d={cur.curve} animate={{ d: cur.curve }} transition={{ duration: 0.5 }} fill="none" stroke="url(#pg)" strokeWidth={3} strokeLinecap="round" />
            <defs>
              <linearGradient id="pg" x1="0" y1="1" x2="1" y2="0">
                <stop offset="0" stopColor="#8b5cf6" />
                <stop offset="1" stopColor="#ec4899" />
              </linearGradient>
            </defs>
          </svg>
          <div style={{ display: "grid", gap: 7 }}>
            <div>
              <div style={{ display: "flex", justifyContent: "space-between", fontSize: 11, color: "var(--muted)", marginBottom: 3 }}>
                <span>Stabiliser</span>
                <span className="mono">{cur.smooth}%</span>
              </div>
              <div style={{ height: 5, borderRadius: 3, background: "#14151a", overflow: "hidden" }}>
                <motion.div initial={{ width: `${cur.smooth}%` }} animate={{ width: `${cur.smooth}%` }} transition={{ duration: 0.45 }} style={{ height: "100%", background: "var(--grad)" }} />
              </div>
            </div>
            <div style={{ display: "flex", justifyContent: "space-between", fontSize: 11, color: "var(--muted)" }}>
              <span>Tapered ends</span>
              <span style={{ color: cur.taper ? "var(--green)" : "var(--faint)", fontWeight: 700 }}>{cur.taper ? "On" : "Off"}</span>
            </div>
          </div>
        </div>

        <div style={{ borderRadius: 9, background: "#fbfbf9", padding: "6px 10px" }}>
          <svg viewBox="0 0 210 22" style={{ width: "100%", height: 22, display: "block" }}>
            <motion.path
              initial={{ strokeWidth: cur.w[1] }}
              animate={{ strokeWidth: cur.w[1] }}
              strokeWidth={cur.w[1]}
              d="M 8 13 Q 58 3, 105 11 T 202 10"
              fill="none"
              stroke="#7c3aed"
              strokeDasharray={LINE_STYLES[lineIdx].dash}
              strokeLinecap="round"
            />
          </svg>
          <div style={{ display: "flex", gap: 4, marginTop: 4 }}>
            {LINE_STYLES.map((ls, i) => (
              <span
                key={ls.name}
                onClick={() => setLineIdx(i)}
                style={{
                  flex: 1,
                  textAlign: "center",
                  fontSize: 10,
                  fontWeight: 600,
                  padding: "2px 4px",
                  borderRadius: 5,
                  cursor: "pointer",
                  background: lineIdx === i ? "#ede9fe" : "transparent",
                  color: lineIdx === i ? "#6d28d9" : "#71717a",
                }}
              >
                {ls.name}
              </span>
            ))}
          </div>
        </div>
      </div>
    </Card>
  );
}

// ---- 3. Highlighter Snap to text, Fill tool (B) & Precise/Whole Eraser (E) ----
export function HighlighterFillEraserCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [tab, setTab] = useState<0 | 1 | 2>(0); // 0 Highlighter snap, 1 Fill, 2 Eraser

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setTab((v) => ((v + 1) % 3) as 0 | 1 | 2), 2400);
    return () => clearInterval(t);
  }, [inView]);

  return (
    <Card>
      <CardHead
        kicker="Highlighter · Fill · Eraser"
        title="Snap highlights to text, fill loops & erase precisely."
        body="Highlighter (H) straightens to the words on PDFs or notes. Fill (B) fills any shape or closed hand-drawn loop. Eraser (E) removes whole strokes or only what it touches."
      />
      <div ref={ref} style={{ marginTop: 18, borderRadius: 14, background: "#fbfbf9", padding: 12, height: 220, display: "flex", flexDirection: "column", justifyContent: "space-between", overflow: "hidden" }}>
        <div style={{ display: "flex", gap: 5 }}>
          {[
            { icon: <Highlighter size={12} />, label: "Snap H" },
            { icon: <PaintBucket size={12} />, label: "Fill B" },
            { icon: <Eraser size={12} />, label: "Precise E" },
          ].map((b, i) => (
            <button
              key={b.label}
              onClick={() => setTab(i as 0 | 1 | 2)}
              style={{
                flex: 1,
                display: "inline-flex",
                alignItems: "center",
                justifyContent: "center",
                gap: 4,
                padding: "5px 6px",
                borderRadius: 8,
                fontSize: 11,
                fontWeight: 700,
                background: tab === i ? "#7c3aed" : "#ececf0",
                color: tab === i ? "#fff" : "#3f3f46",
              }}
            >
              {b.icon} {b.label}
            </button>
          ))}
        </div>

        <div style={{ flex: 1, display: "grid", placeItems: "center", position: "relative" }}>
          <AnimatePresence mode="wait" initial={false}>
            {tab === 0 && (
              <motion.div key="hl" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} style={{ width: "100%", padding: "0 10px" }}>
                <div style={{ position: "relative", fontSize: 15, fontWeight: 600, color: "#1f2937", lineHeight: 1.8 }}>
                  Every continuous function on a{" "}
                  <span style={{ position: "relative", display: "inline-block" }}>
                    <motion.span
                      initial={{ scaleX: 0 }}
                      animate={{ scaleX: 1 }}
                      transition={{ duration: 0.9, ease: "easeOut" }}
                      style={{ position: "absolute", inset: "3px -3px", background: "rgba(250, 204, 21, 0.55)", borderRadius: 3, transformOrigin: "left", zIndex: 0 }}
                    />
                    <span style={{ position: "relative", zIndex: 1 }}>compact set</span>
                  </span>{" "}
                  is bounded.
                </div>
                <div style={{ fontSize: 11, color: "#6b7280", marginTop: 10 }}>Snap to text: crooked swipe → clean band over words</div>
              </motion.div>
            )}
            {tab === 1 && (
              <motion.svg key="fill" viewBox="0 0 240 120" style={{ width: "100%", height: 120 }} initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}>
                <motion.path
                  d="M 55 62 C 52 24, 178 18, 184 58 C 190 98, 60 102, 55 62 Z"
                  stroke="#7c3aed"
                  strokeWidth={3}
                  initial={{ fill: "rgba(139,92,246,0)" }}
                  animate={{ fill: "rgba(139,92,246,0.28)" }}
                  transition={{ duration: 0.7, delay: 0.35 }}
                />
                <motion.circle cx="120" cy="60" r="6" fill="#7c3aed" initial={{ scale: 1.5, opacity: 1 }} animate={{ scale: 0, opacity: 0 }} transition={{ duration: 0.5, delay: 0.35 }} />
                <text x="120" y="65" textAnchor="middle" fontSize="13" fontWeight="700" fill="#4c1d95">Hand-drawn loop filled</text>
              </motion.svg>
            )}
            {tab === 2 && (
              <motion.svg key="er" viewBox="0 0 240 120" style={{ width: "100%", height: 120 }} initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}>
                <path d="M 30 62 C 62 32, 86 92, 114 60" fill="none" stroke="#2563eb" strokeWidth={4.5} strokeLinecap="round" />
                <motion.path
                  d="M 114 60 C 136 32, 162 90, 210 56"
                  fill="none"
                  stroke="#2563eb"
                  strokeWidth={4.5}
                  strokeLinecap="round"
                  initial={{ pathLength: 1 }}
                  animate={{ pathLength: 0.35 }}
                  transition={{ duration: 0.9, delay: 0.3 }}
                />
                <motion.circle
                  cx="132"
                  cy="56"
                  r="11"
                  fill="rgba(239,68,68,.2)"
                  stroke="#ef4444"
                  strokeWidth="1.8"
                  initial={{ x: 60 }}
                  animate={{ x: 0 }}
                  transition={{ duration: 0.9, delay: 0.3 }}
                />
                <text x="120" y="108" textAnchor="middle" fontSize="11" fill="#52525b">Precise mode splits &amp; erases only what it touches</text>
              </motion.svg>
            )}
          </AnimatePresence>
        </div>
      </div>
    </Card>
  );
}

// ---- 4. Draw & hold shape snap + 11 shapes & hand-drawn look ----
export function ShapeSnapCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [step, setStep] = useState<0 | 1 | 2>(0);

  useEffect(() => {
    if (!inView) return;
    const delays = [1500, 1400, 1600];
    const t = setTimeout(() => setStep((s) => ((s + 1) % 3) as 0 | 1 | 2), delays[step]);
    return () => clearTimeout(t);
  }, [inView, step]);

  return (
    <Card>
      <CardHead
        kicker="11 Shapes & draw-and-hold"
        title="Snap rough strokes into clean shapes."
        body="Line, arrow, double arrow, rectangle, rounded rect, ellipse, triangle, diamond, pentagon, hexagon & star. Draw and hold to snap, or toggle Hand-drawn look."
      />
      <div
        ref={ref}
        style={{
          marginTop: 18,
          height: 220,
          borderRadius: 14,
          background: "#fbfbf9",
          position: "relative",
          overflow: "hidden",
          backgroundImage: "radial-gradient(rgba(0,0,0,.1) 1px, transparent 1px)",
          backgroundSize: "16px 16px",
        }}
      >
        <svg viewBox="0 0 300 200" style={{ width: "100%", height: "100%" }}>
          <AnimatePresence mode="wait" initial={false}>
            {step === 0 && (
              <motion.g key="rough" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} transition={{ duration: 0.2 }}>
                <motion.path
                  d="M 66 56 C 110 49, 175 59, 232 52 C 238 92, 229 124, 234 150 C 175 156, 118 144, 62 152 C 58 112, 69 80, 66 56"
                  fill="none"
                  stroke="#7c3aed"
                  strokeWidth={3.2}
                  strokeLinecap="round"
                  initial={{ pathLength: 0 }}
                  animate={{ pathLength: 1 }}
                  transition={{ duration: 0.9, ease: "easeInOut" }}
                />
                <motion.circle cx="66" cy="56" r="5" fill="#8b5cf6" initial={{ scale: 0 }} animate={{ scale: [0, 1.3, 1] }} transition={{ delay: 0.9, duration: 0.35 }} />
              </motion.g>
            )}
            {step === 1 && (
              <motion.g key="clean" initial={{ scale: 0.96, opacity: 0.6 }} animate={{ scale: 1, opacity: 1 }} exit={{ opacity: 0 }} transition={{ type: "spring", stiffness: 320, damping: 20 }}>
                <rect x="64" y="52" width="172" height="98" rx="14" fill="rgba(139,92,246,.14)" stroke="#7c3aed" strokeWidth="3" />
                <text x="150" y="108" textAnchor="middle" fontFamily="var(--font-inter)" fontWeight="700" fontSize="18" fill="#4c1d95">
                  Snapped!
                </text>
              </motion.g>
            )}
            {step === 2 && (
              <motion.g key="sketch" initial={{ opacity: 0, scale: 0.97 }} animate={{ opacity: 1, scale: 1 }} exit={{ opacity: 0 }} transition={{ duration: 0.25 }}>
                <rect x="64" y="52" width="172" height="98" rx="14" fill="#fef3c7" stroke="#d97706" strokeWidth="2.8" strokeDasharray="8 5" />
                <path d="M 67 55 L 234 53 M 235 55 L 233 149 M 234 148 L 65 151 M 66 149 L 65 54" fill="none" stroke="#d97706" strokeWidth="1.5" opacity="0.55" />
                <text x="150" y="108" textAnchor="middle" fontFamily="var(--font-kalam)" fontWeight="700" fontSize="20" fill="#78350f">
                  Hand-drawn ✎
                </text>
              </motion.g>
            )}
          </AnimatePresence>
        </svg>
        <div style={{ position: "absolute", left: 12, bottom: 10, right: 12, display: "flex", justifyContent: "space-between", fontSize: 11.5, color: "#52525b" }}>
          <span style={{ fontWeight: 600 }}>{step === 0 ? "Draw & hold still…" : step === 1 ? "Snapped to rounded rect" : "Hand-drawn + corner radius"}</span>
          <span style={{ color: "#7c3aed", fontWeight: 700 }}>Shift = square</span>
        </div>
      </div>
    </Card>
  );
}

// ---- 5. Diagrams: drag a box, the connector stays stuck ----
export function DiagramCard() {
  const area = useRef<HTMLDivElement>(null);
  const ax = useMotionValue(0),
    ay = useMotionValue(0);
  const bx = useMotionValue(0),
    by = useMotionValue(0);
  const A = { x: 22, y: 28, w: 120, h: 56 },
    B = { x: 168, y: 138, w: 124, h: 56 };
  const path = useTransform([ax, ay, bx, by], ([x1, y1, x2, y2]: number[]) => {
    const sx = A.x + A.w / 2 + x1,
      sy = A.y + A.h + y1;
    const ex = B.x + x2,
      ey = B.y + B.h / 2 + y2;
    return `M ${sx} ${sy} C ${sx} ${sy + 50}, ${ex - 65} ${ey}, ${ex - 6} ${ey}`;
  });
  const head = useTransform([bx, by], ([x2, y2]: number[]) => {
    const ex = B.x + x2 - 4,
      ey = B.y + B.h / 2 + y2;
    return `M ${ex - 11} ${ey - 7} L ${ex} ${ey} L ${ex - 11} ${ey + 7}`;
  });
  const box = (b: typeof A, x: typeof ax, y: typeof ay, fill: string, stroke: string, ink: string, label: string) => (
    <motion.div
      drag
      dragConstraints={area}
      dragMomentum={false}
      whileDrag={{ scale: 1.04, cursor: "grabbing" }}
      style={{
        x,
        y,
        position: "absolute",
        left: b.x,
        top: b.y,
        width: b.w,
        height: b.h,
        borderRadius: 14,
        cursor: "grab",
        background: fill,
        border: `2.5px solid ${stroke}`,
        display: "grid",
        placeItems: "center",
        fontFamily: "var(--font-kalam)",
        fontWeight: 700,
        fontSize: 21,
        color: ink,
        userSelect: "none",
        touchAction: "none",
        boxShadow: "0 6px 16px rgba(0,0,0,.12)",
      }}
    >
      {label}
      <span
        style={{
          position: "absolute",
          right: -9,
          width: 16,
          height: 16,
          borderRadius: "50%",
          background: "#fff",
          border: `1.5px solid ${stroke}`,
          display: "grid",
          placeItems: "center",
          fontSize: 11,
          lineHeight: 1,
          fontFamily: "var(--font-inter)",
          color: stroke,
        }}
      >
        +
      </span>
    </motion.div>
  );
  return (
    <Card>
      <CardHead
        kicker="Diagrams"
        title="Connectors that stick."
        body="Bendable arrows with labels, double-click a shape to type inside, and + handles or ⌘←↑→↓ to grow flowcharts. Drag a box: its arrow follows."
      />
      <div
        ref={area}
        style={{
          position: "relative",
          height: 220,
          marginTop: 18,
          borderRadius: 14,
          background: "#fbfbf9",
          overflow: "hidden",
          backgroundImage: "radial-gradient(rgba(0,0,0,.13) 1px, transparent 1px)",
          backgroundSize: "18px 18px",
        }}
      >
        <svg style={{ position: "absolute", inset: 0, width: "100%", height: "100%", pointerEvents: "none" }}>
          <motion.path d={path} fill="none" stroke="#475569" strokeWidth={2.4} strokeLinecap="round" />
          <motion.path d={head} fill="none" stroke="#475569" strokeWidth={2.4} strokeLinecap="round" strokeLinejoin="round" />
        </svg>
        {box(A, ax, ay, "#ede9fe", "#7c3aed", "#4c1d95", "Lecture")}
        {box(B, bx, by, "#dcfce7", "#16a34a", "#14532d", "Summary")}
        <span style={{ position: "absolute", right: 12, bottom: 10, fontSize: 11.5, color: "#71717a" }}>drag the boxes ↔</span>
      </div>
    </Card>
  );
}

// ---- 6. Lasso (V), Object Select (A), Rotate, Lock, Opacity & Clean Ink (tablets) ----
export function SelectionCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [phase, setPhase] = useState(0); // 0 lasso, 1 rotate + opacity, 2 locked

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setPhase((p) => (p + 1) % 3), 1900);
    return () => clearInterval(t);
  }, [inView]);

  return (
    <Card>
      <CardHead
        kicker="Lasso · Objects · Lock"
        title="Select, rotate, group, lock & swap shapes."
        body="Lasso (V) or Object box-select (A): rotate by the corner knob, group (⌘G), lock (⇧⌘L), set X/Y/W/H, opacity, front/back (⌘]/⌘[), plus Clean ink on tablets."
      />
      <div ref={ref} style={{ marginTop: 18, height: 220, borderRadius: 14, background: "#fbfbf9", position: "relative", overflow: "hidden" }}>
        <svg viewBox="0 0 300 180" style={{ width: "100%", height: "100%" }}>
          <motion.g
            initial={{ rotate: 0, opacity: 1 }}
            animate={{ rotate: phase === 1 ? -7 : 0, opacity: phase === 1 ? 0.72 : 1 }}
            transition={{ type: "spring", stiffness: 200, damping: 18 }}
            style={{ transformOrigin: "150px 96px" }}
          >
            <rect x="74" y="64" width="152" height="64" rx="12" fill="#ede9fe" stroke="#7c3aed" strokeWidth="2.5" />
            <text x="150" y="102" textAnchor="middle" fontFamily="var(--font-kalam)" fontWeight="700" fontSize="22" fill="#4c1d95">
              Diagram Node
            </text>
            <rect x="64" y="54" width="172" height="84" rx="6" fill="none" stroke={phase === 2 ? "#ef4444" : "#8b5cf6"} strokeWidth="1.6" strokeDasharray="4 4" />
            <circle cx="236" cy="138" r="7" fill={phase === 2 ? "#ef4444" : "#8b5cf6"} stroke="#fff" strokeWidth="2" />
          </motion.g>
          {phase === 0 && (
            <motion.ellipse
              cx="150"
              cy="96"
              rx="105"
              ry="52"
              fill="rgba(139,92,246,.07)"
              stroke="#8b5cf6"
              strokeWidth="2"
              strokeDasharray="6 4"
              initial={{ pathLength: 0, opacity: 0.9 }}
              animate={{ pathLength: 1, opacity: 0 }}
              transition={{ duration: 1.2 }}
            />
          )}
        </svg>
        <div style={{ position: "absolute", top: 10, left: 10, right: 10, display: "flex", gap: 6, justifyContent: "center" }}>
          <span
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: 5,
              padding: "4px 10px",
              borderRadius: 999,
              background: "#222329",
              color: "#fff",
              fontSize: 11.5,
              fontWeight: 600,
            }}
          >
            {phase === 0 ? "Lasso V / Box A" : phase === 1 ? <><RotateCw size={11} color="#a78bfa" /> Rotate · 72% opacity</> : <><Lock size={11} color="#fca5a5" /> Locked ⇧⌘L</>}
          </span>
        </div>
      </div>
    </Card>
  );
}

// ---- 7. Zoom writing window (Z) ----
export function ZoomWindowCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [step, setStep] = useState(0); // 0 box left, 1 box advanced right

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setStep((s) => (s + 1) % 2), 2500);
    return () => clearInterval(t);
  }, [inView]);

  return (
    <Card span={2}>
      <div style={{ display: "grid", gridTemplateColumns: "minmax(0,1fr) minmax(0,1.25fr)", gap: 24, alignItems: "center" }} className="stack-sm">
        <CardHead
          kicker="Zoom writing window · Z"
          title="Write big, land neat and small."
          body="Open a magnified strip along the bottom of the screen. Every tool works inside it; writing past 72% advances the box along the line, or drop to the next line with ↵."
        />
        <div
          ref={ref}
          style={{
            borderRadius: 14,
            background: "#fbf6e4",
            overflow: "hidden",
            border: "1px solid rgba(255,255,255,.1)",
            boxShadow: "0 16px 40px rgba(0,0,0,.35)",
          }}
        >
          <div
            style={{
              height: 114,
              padding: "14px 18px",
              position: "relative",
              backgroundImage: "repeating-linear-gradient(to bottom, transparent 0 21px, rgba(59,130,246,.22) 21px 22px)",
            }}
          >
            <div style={{ fontFamily: "var(--font-caveat)", fontSize: 18, color: "#1d1d22", lineHeight: "22px" }}>
              Theorem 3.2 — Every compact set
            </div>
            <div style={{ display: "flex", gap: 6, alignItems: "center", fontFamily: "var(--font-caveat)", fontSize: 18, color: "#2563eb", lineHeight: "22px", marginTop: 1 }}>
              <span>is closed &amp;</span>
              <motion.span initial={{ opacity: 0.15 }} animate={{ opacity: step === 1 ? 1 : 0.15 }} transition={{ duration: 0.4 }}>
                bounded.
              </motion.span>
            </div>
            <motion.div
              initial={{ left: 18 }}
              animate={{ left: step === 0 ? 18 : 108 }}
              transition={{ type: "spring", stiffness: 210, damping: 22 }}
              style={{
                position: "absolute",
                top: 34,
                width: 112,
                height: 30,
                border: "2px solid #8b5cf6",
                borderRadius: 5,
                background: "rgba(139,92,246,.1)",
              }}
            />
          </div>

          <div style={{ background: "#1e1f24", padding: "8px 12px 10px", borderTop: "2px solid #8b5cf6" }}>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", fontSize: 11, color: "var(--muted)", marginBottom: 6 }}>
              <span style={{ color: "#c4b5fd", fontWeight: 700 }}>ZOOM WINDOW · Z</span>
              <span className="mono" style={{ display: "inline-flex", gap: 6 }}>
                <span>‹</span>
                <span>›</span>
                <span>↵</span>
              </span>
            </div>
            <div
              style={{
                height: 60,
                borderRadius: 8,
                background: "#fbf6e4",
                display: "flex",
                alignItems: "center",
                padding: "0 16px",
                backgroundImage: "linear-gradient(to bottom, transparent 42px, rgba(59,130,246,.3) 42px, rgba(59,130,246,.3) 44px, transparent 44px)",
              }}
            >
              <AnimatePresence mode="wait" initial={false}>
                <motion.div
                  key={step}
                  initial={{ opacity: 0, x: 10 }}
                  animate={{ opacity: 1, x: 0 }}
                  exit={{ opacity: 0, x: -12 }}
                  transition={{ duration: 0.35 }}
                  style={{ fontFamily: "var(--font-caveat)", fontSize: 34, color: "#2563eb", fontWeight: 600 }}
                >
                  {step === 0 ? "is closed &" : "bounded."}
                </motion.div>
              </AnimatePresence>
            </div>
          </div>
        </div>
      </div>
    </Card>
  );
}

// ---- 8. Eyedropper (I), Colour wheel, Laser (L) & Favourites (1–8) ----
export function QuickToolsCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [fav, setFav] = useState(0);
  const favs = [
    { key: 1, c: "#2563eb" },
    { key: 2, c: "#7c3aed" },
    { key: 3, c: "#ec4899" },
    { key: 4, c: "#0d9488" },
  ];

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setFav((f) => (f + 1) % favs.length), 1600);
    return () => clearInterval(t);
  }, [inView, favs.length]);

  return (
    <Card>
      <CardHead
        kicker="Eyedropper · Laser · 1–8"
        title="Sample colours, point & pin 8 favourites."
        body="Eyedropper (I) picks colours from ink, photos or PDFs, plus a custom colour wheel. Laser (L) fades as you present. Star pens to keys 1–8 (⇧F)."
      />
      <div ref={ref} style={{ marginTop: 18, display: "grid", gap: 10 }}>
        <div style={{ height: 128, borderRadius: 12, background: "#fbfbf9", position: "relative", overflow: "hidden", padding: 12 }}>
          <svg viewBox="0 0 260 110" style={{ position: "absolute", inset: 0, width: "100%", height: "100%" }}>
            <motion.path
              d="M 24 78 C 60 20, 120 88, 174 34 S 224 44, 238 28"
              fill="none"
              stroke="#e11d48"
              strokeWidth={4}
              strokeLinecap="round"
              initial={{ pathLength: 0, opacity: 0.9 }}
              animate={inView ? { pathLength: [0, 1, 1], opacity: [0.95, 0.95, 0] } : { pathLength: 0, opacity: 0.9 }}
              transition={{ duration: 2.2, repeat: Infinity, repeatDelay: 0.6 }}
            />
            <motion.circle
              cx="238"
              cy="28"
              r="5.5"
              fill="#e11d48"
              initial={{ scale: 0.8, opacity: 0.6 }}
              animate={inView ? { scale: [0.8, 1.35, 0.9], opacity: [0.6, 1, 0.6] } : { scale: 0.8, opacity: 0.6 }}
              transition={{ duration: 1.4, repeat: Infinity }}
            />
          </svg>
          <motion.div
            initial={{ x: 0 }}
            animate={inView ? { x: [0, 42, 0] } : { x: 0 }}
            transition={{ duration: 3.2, repeat: Infinity, ease: "easeInOut" }}
            style={{
              position: "absolute",
              left: 16,
              bottom: 12,
              display: "flex",
              alignItems: "center",
              gap: 6,
              padding: "5px 10px",
              borderRadius: 999,
              background: "#1e1f24",
              color: "#fff",
              fontSize: 11.5,
              boxShadow: "0 8px 20px rgba(0,0,0,.25)",
            }}
          >
            <Pipette size={13} color="#a78bfa" />
            <span style={{ width: 12, height: 12, borderRadius: "50%", background: favs[fav].c }} />
            <span className="mono">{favs[fav].c}</span>
          </motion.div>
        </div>
        <div style={{ display: "flex", gap: 6 }}>
          {favs.map((f, i) => (
            <div
              key={f.key}
              onClick={() => setFav(i)}
              style={{
                flex: 1,
                cursor: "pointer",
                padding: "6px 8px",
                borderRadius: 10,
                background: fav === i ? "rgba(139,92,246,.2)" : "#202127",
                border: fav === i ? "1px solid var(--violet)" : "1px solid var(--line)",
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                fontSize: 12,
              }}
            >
              <span style={{ width: 12, height: 12, borderRadius: "50%", background: f.c }} />
              <span className="mono" style={{ color: fav === i ? "#fff" : "var(--faint)" }}>
                {f.key}
              </span>
            </div>
          ))}
          <span style={{ width: 32, borderRadius: 10, background: "#202127", display: "grid", placeItems: "center", color: "#facc15" }}>
            <Star size={14} fill="#facc15" />
          </span>
        </div>
      </div>
    </Card>
  );
}
