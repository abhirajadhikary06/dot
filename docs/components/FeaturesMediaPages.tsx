"use client";

import { animate, AnimatePresence, motion, useInView } from "motion/react";
import { useEffect, useRef, useState } from "react";
import { ArrowLeftRight, Calculator, Crop, ExternalLink, FileArchive, FileDown, Infinity as InfinityIcon, Image as ImageIcon, Plus, Search, Sticker } from "lucide-react";
import { INK } from "@/lib/ink";
import { AnimatedInk, WrittenText } from "./AnimatedInk";
import { Card, CardHead } from "./FeatureShell";

// ---- 9. Floating 6-tab Scientific Calculator (⇧M) + Multi-line Inline Text Math ----
const CALC_TABS = [
  { name: "Sci", expr: "d/dx(sin(x), π/3) · ∫x² dx", ans: "0.5 · DEG" },
  { name: "Solve", expr: "x² − 5x + 6 = 0", ans: "x = 2, 3" },
  { name: "Stats", expr: "12, 15, 18, 21, 24", ans: "x̄ = 18 · σ = 4.24" },
  { name: "Units", expr: "25 km → mi", ans: "15.5343 mi" },
  { name: "Base-N", expr: "0xFF & 0b10101010", ans: "DEC 170 · 0xAA" },
  { name: "Const", expr: "c · h · Nₐ · φ", ans: "299792458 m/s" },
];

export function CalculatorCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [tab, setTab] = useState(0);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setTab((v) => (v + 1) % CALC_TABS.length), 2000);
    return () => clearInterval(t);
  }, [inView]);

  const cur = CALC_TABS[tab];

  return (
    <Card span={2}>
      <div style={{ display: "grid", gridTemplateColumns: "minmax(0,1fr) minmax(0,1.25fr)", gap: 24, alignItems: "center" }} className="stack-sm">
        <CardHead
          kicker="Calculator (⇧M) & inline math"
          title="Scientific calculator & live math in notes."
          body="Floating calculator with 6 tabs (Sci, Solve, Stats, Units, Base-N, Const) and Insert onto page. Or type variables & units in any text box and press Tab or ⌘⌥=."
        />
        <div ref={ref} style={{ display: "grid", gap: 10 }}>
          <div style={{ borderRadius: 14, background: "#16171c", border: "1px solid rgba(255,255,255,.1)", padding: 12, boxShadow: "0 16px 36px rgba(0,0,0,.4)" }}>
            <div style={{ display: "flex", gap: 4, marginBottom: 10, flexWrap: "wrap" }}>
              {CALC_TABS.map((t, i) => (
                <button
                  key={t.name}
                  onClick={() => setTab(i)}
                  style={{
                    fontSize: 10.5,
                    fontWeight: 700,
                    padding: "4px 7px",
                    borderRadius: 7,
                    background: tab === i ? "var(--violet)" : "#23242b",
                    color: tab === i ? "#fff" : "var(--muted)",
                  }}
                >
                  {t.name}
                </button>
              ))}
              <span style={{ marginLeft: "auto", color: "var(--faint)", display: "inline-flex", alignItems: "center", gap: 4, fontSize: 10.5 }}>
                <Calculator size={11} /> FRAC · Insert
              </span>
            </div>
            <div style={{ borderRadius: 10, background: "#0e0f13", padding: "10px 12px", border: "1px solid rgba(255,255,255,.06)" }}>
              <AnimatePresence mode="wait" initial={false}>
                <motion.div key={tab} initial={{ opacity: 0, y: 6 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -6 }} transition={{ duration: 0.22 }}>
                  <div className="mono" style={{ fontSize: 12, color: "var(--muted)" }}>{cur.expr}</div>
                  <div className="mono" style={{ fontSize: 19, fontWeight: 800, color: "#e9d5ff", textAlign: "right", marginTop: 4 }}>{cur.ans}</div>
                </motion.div>
              </AnimatePresence>
            </div>
          </div>

          <div style={{ borderRadius: 12, background: "#fbf6e4", padding: "9px 13px", color: "#1d1d22", display: "flex", alignItems: "center", justifyContent: "space-between", gap: 10 }}>
            <div className="mono" style={{ fontSize: 12, fontWeight: 600, lineHeight: 1.45 }}>
              <span style={{ color: "#6b7280" }}>r = 5</span>
              <br />
              area = pi*r^2 =
            </div>
            <motion.span
              animate={inView ? { scale: [0.96, 1.04, 1] } : {}}
              transition={{ duration: 1.6, repeat: Infinity, repeatDelay: 1.2 }}
              className="mono"
              style={{ fontSize: 12, fontWeight: 800, padding: "5px 9px", borderRadius: 8, background: "#7c3aed", color: "#fff", whiteSpace: "nowrap" }}
            >
              = 78.5398 · Tab
            </motion.span>
          </div>
        </div>
      </div>
    </Card>
  );
}

// ---- 10. PDF annotation, Find (⌘F) & Insert PDF pages (⇧⌘P) ----
export function PdfCard() {
  const ref = useRef<HTMLDivElement>(null);
  const play = useInView(ref, { once: true, margin: "-60px" });
  const [find, setFind] = useState(false);
  useEffect(() => {
    if (!play) return;
    const t = setTimeout(() => setFind(true), 2100);
    return () => clearTimeout(t);
  }, [play]);
  return (
    <Card>
      <CardHead
        kicker="Annotate any PDF"
        title="Write on slides, papers & insert PDF pages."
        body="Original PDF pages stay crisp and selectable on export. Search text inside any PDF (⌘F) or insert pages from another PDF (⇧⌘P)."
      />
      <div
        ref={ref}
        style={{
          position: "relative",
          marginTop: 18,
          borderRadius: 12,
          background: "#fff",
          height: 225,
          overflow: "hidden",
          boxShadow: "0 10px 30px rgba(0,0,0,.35)",
        }}
      >
        <div style={{ padding: "16px 18px", color: "#1f2937", fontSize: 11.5 }}>
          <div style={{ display: "inline-block", background: "#2563eb", color: "#fff", fontWeight: 700, fontSize: 10.5, padding: "2px 7px", borderRadius: 5 }}>Q4</div>
          <span style={{ fontWeight: 700, marginLeft: 8, fontSize: 12.5 }}>Show that X = {"{"}(x₁, x₂): 9x₁² + 4x₂² ≤ 36{"}"} is convex.</span>
          <p style={{ margin: "8px 0 0", lineHeight: 1.55, color: "#374151" }}>
            A set S is{" "}
            <mark style={{ background: find ? "rgba(250,204,21,.65)" : "transparent", transition: "background .4s", padding: "0 2px", borderRadius: 3 }}>
              convex
            </mark>{" "}
            if for any X₁, X₂ ∈ S, the segment joining them stays in S…
          </p>
          <svg viewBox="0 0 160 100" style={{ width: 130, marginTop: 6 }}>
            <ellipse cx="80" cy="50" rx="38" ry="44" fill="#a7f3d0" stroke="#059669" strokeWidth="2" />
            <line x1="20" y1="50" x2="140" y2="50" stroke="#6b7280" />
            <line x1="80" y1="2" x2="80" y2="98" stroke="#6b7280" />
          </svg>
        </div>
        <svg viewBox="0 0 400 240" style={{ position: "absolute", inset: 0, width: "100%", height: "100%", pointerEvents: "none" }}>
          <AnimatedInk ctrl={[[196, 130], [238, 114], [290, 122], [320, 140]]} penId="fountain" color={INK.red} delay={0.3} duration={0.5} play={play} />
          <WrittenText x={210} y={176} text="ellipse ⇒ convex ✓" size={23} color={INK.red} delay={0.8} duration={1.0} play={play} />
          <AnimatedInk ctrl={[[54, 158], [70, 134], [104, 156]]} penId="ballpoint" color={INK.blue} delay={1.8} duration={0.4} play={play} />
        </svg>
        <AnimatePresence>
          {find && (
            <motion.div
              initial={{ opacity: 0, y: -8 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0 }}
              style={{
                position: "absolute",
                top: 8,
                right: 8,
                display: "flex",
                alignItems: "center",
                gap: 7,
                padding: "5px 9px",
                borderRadius: 9,
                background: "#26272c",
                color: "#eee",
                fontSize: 11.5,
              }}
            >
              <Search size={12} /> convex <span style={{ color: "#9b9aab" }}>1 of 3</span>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </Card>
  );
}

// ---- 11. Split View (⌘\) & Multi-Window (⇧⌘N / ⌥Tab) ----
export function SplitViewCard() {
  const areaRef = useRef<HTMLDivElement>(null);
  const inView = useInView(areaRef);
  const [splitPct, setSplitPct] = useState(50);
  const [swapped, setSwapped] = useState(false);
  const [dragging, setDragging] = useState(false);

  useEffect(() => {
    if (!inView || dragging) return;
    const seq = [50, 62, 42, 50];
    let idx = 0;
    const t = setInterval(() => {
      idx = (idx + 1) % seq.length;
      setSplitPct(seq[idx]);
    }, 2400);
    return () => clearInterval(t);
  }, [inView, dragging]);

  const updateFromPointer = (clientX: number) => {
    const el = areaRef.current;
    if (!el) return;
    const r = el.getBoundingClientRect();
    const pct = Math.round(((clientX - r.left) / Math.max(1, r.width)) * 100);
    setSplitPct(Math.max(28, Math.min(72, pct)));
  };

  const pdfPane = (
    <div style={{ width: "100%", height: "100%", borderRadius: 9, background: "#fff", padding: 10, color: "#1f2937", overflow: "hidden" }}>
      <div style={{ fontSize: 10, fontWeight: 800, color: "#2563eb", letterSpacing: ".06em" }}>LECTURE 7.PDF</div>
      <div style={{ fontSize: 11, fontWeight: 700, marginTop: 4 }}>Dynamic Programming</div>
      <div style={{ height: 4, width: "85%", background: "#e5e7eb", borderRadius: 2, marginTop: 8 }} />
      <div style={{ height: 4, width: "70%", background: "#e5e7eb", borderRadius: 2, marginTop: 5 }} />
      <div style={{ marginTop: 10, padding: 6, borderRadius: 6, background: "#fef3c7", fontSize: 10, color: "#92400e", fontWeight: 600 }}>
        opt[i] = max(vᵢ + opt[p(i)], opt[i−1])
      </div>
    </div>
  );

  const notesPane = (
    <div
      style={{
        width: "100%",
        height: "100%",
        borderRadius: 9,
        background: "#fbf6e4",
        padding: 10,
        color: "#1c1c22",
        overflow: "hidden",
        backgroundImage: "repeating-linear-gradient(to bottom, transparent 0 17px, rgba(59,130,246,.22) 17px 18px)",
      }}
    >
      <div style={{ fontSize: 10, fontWeight: 800, color: "#7c3aed", letterSpacing: ".06em" }}>NOTES.DOTT</div>
      <div style={{ fontFamily: "var(--font-caveat)", fontSize: 20, marginTop: 4, lineHeight: 1.2 }}>
        Memoize subproblems
        <br />
        <span style={{ color: "#2563eb" }}>→ O(n log n)</span>
      </div>
    </div>
  );

  return (
    <Card span={2}>
      <div style={{ display: "grid", gridTemplateColumns: "minmax(0,1fr) minmax(0,1.25fr)", gap: 24, alignItems: "center" }} className="stack-sm">
        <CardHead
          kicker="Split view (⌘\) & windows"
          title="Two notebooks side by side."
          body="Open a PDF on one side and your notes on the other. Drag the violet bar to resize, click Swap, or open extra windows (⇧⌘N)."
        />
        <div style={{ borderRadius: 14, overflow: "hidden", background: "#141519", border: "1px solid var(--line-2)", boxShadow: "0 18px 44px rgba(0,0,0,.45)" }}>
          <div style={{ height: 30, background: "#23242a", display: "flex", alignItems: "center", padding: "0 10px", gap: 6, fontSize: 11, color: "var(--muted)" }}>
            <span style={{ width: 8, height: 8, borderRadius: "50%", background: "#ff5f57" }} />
            <span style={{ width: 8, height: 8, borderRadius: "50%", background: "#febc2e" }} />
            <span style={{ width: 8, height: 8, borderRadius: "50%", background: "#28c840" }} />
            <button
              onClick={() => setSwapped((s) => !s)}
              style={{
                marginLeft: "auto",
                display: "inline-flex",
                alignItems: "center",
                gap: 4,
                padding: "3px 8px",
                borderRadius: 6,
                background: "rgba(139,92,246,.2)",
                color: "#ddd6fe",
                fontSize: 10.5,
                fontWeight: 700,
              }}
            >
              <ArrowLeftRight size={11} /> Swap · {splitPct}/{100 - splitPct}
            </button>
          </div>
          <div
            ref={areaRef}
            onPointerMove={(e) => dragging && updateFromPointer(e.clientX)}
            onPointerUp={() => setDragging(false)}
            onPointerCancel={() => setDragging(false)}
            style={{ display: "flex", height: 174, padding: 8, gap: 4, position: "relative", userSelect: "none" }}
          >
            <motion.div animate={{ width: `${splitPct}%` }} transition={{ duration: dragging ? 0 : 0.45, ease: [0.22, 1, 0.36, 1] }} style={{ minWidth: 0 }}>
              {swapped ? notesPane : pdfPane}
            </motion.div>
            <div
              onPointerDown={(e) => {
                (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
                setDragging(true);
              }}
              title="Drag to resize"
              style={{ width: 12, display: "grid", placeItems: "center", flex: "none", cursor: "col-resize", touchAction: "none" }}
            >
              <div style={{ width: 4, height: 40, borderRadius: 4, background: dragging ? "#ec4899" : "var(--violet)", transition: "background .15s" }} />
            </div>
            <div style={{ flex: 1, minWidth: 0 }}>{swapped ? pdfPane : notesPane}</div>
          </div>
        </div>
      </div>
    </Card>
  );
}

// ---- 12. 29 Templates, Colourful/Dark Papers, Page Setup & ∞ Unlimited Canvas ----
const TEMPLATE_CARDS = [
  { name: "Cornell notes", bg: "#fbfbf9", fg: "#1e293b", line: "#cbd5e1", badge: "Planner" },
  { name: "Blueprint", bg: "#153a66", fg: "#e0f2fe", line: "rgba(186,230,253,.28)", badge: "Dark paper" },
  { name: "Legal pad", bg: "#fff8c4", fg: "#422006", line: "#93c5fd", badge: "Colourful" },
  { name: "Starry night", bg: "#12122b", fg: "#fde68a", line: "rgba(253,230,138,.25)", badge: "Dark paper" },
  { name: "Whiteboard ∞", bg: "#f8fafc", fg: "#7c3aed", line: "rgba(100,116,139,.25)", badge: "Unlimited" },
];

export function TemplatesCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [idx, setIdx] = useState(0);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setIdx((i) => (i + 1) % TEMPLATE_CARDS.length), 1900);
    return () => clearInterval(t);
  }, [inView]);

  const cur = TEMPLATE_CARDS[idx];

  return (
    <Card>
      <CardHead
        kicker="Templates & page setup"
        title="29 papers, planners & ∞ canvas."
        body="Cornell notes, planners, Blueprint, Starry night, Legal pad & ∞ whiteboard. Custom W×H mm, Portrait/Landscape, Apply to all pages, or Use as default."
      />
      <div ref={ref} style={{ marginTop: 18, display: "grid", gap: 8 }}>
        <div style={{ height: 152, borderRadius: 14, background: "#141519", padding: 12, position: "relative", overflow: "hidden" }}>
          <AnimatePresence initial={false}>
            <motion.div
              key={cur.name}
              initial={{ opacity: 0, y: 10, scale: 0.96 }}
              animate={{ opacity: 1, y: 0, scale: 1 }}
              exit={{ opacity: 0, y: -8, scale: 0.96 }}
              transition={{ duration: 0.32, ease: [0.22, 1, 0.36, 1] }}
              style={{
                position: "absolute",
                inset: 12,
                borderRadius: 10,
                background: cur.bg,
                color: cur.fg,
                padding: 12,
                boxShadow: "0 14px 30px rgba(0,0,0,.35)",
                backgroundImage:
                  cur.name === "Whiteboard ∞"
                    ? `radial-gradient(${cur.line} 1.3px, transparent 1.3px)`
                    : `repeating-linear-gradient(to bottom, transparent 0 18px, ${cur.line} 18px 19px)`,
                backgroundSize: cur.name === "Whiteboard ∞" ? "14px 14px" : undefined,
                overflow: "hidden",
              }}
            >
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                <span style={{ fontWeight: 800, fontSize: 14 }}>{cur.name}</span>
                <span style={{ fontSize: 10.5, fontWeight: 700, padding: "2px 8px", borderRadius: 999, background: "rgba(139,92,246,.2)", color: cur.bg.startsWith("#1") ? "#ddd6fe" : "#5b21b6" }}>
                  {cur.badge}
                </span>
              </div>
              {cur.name === "Cornell notes" && (
                <div style={{ display: "grid", gridTemplateColumns: "68px 1fr", gap: 10, marginTop: 8, height: 76, borderTop: "1.5px solid #cbd5e1", borderBottom: "1.5px solid #cbd5e1", paddingTop: 5 }}>
                  <div style={{ borderRight: "1.5px solid #cbd5e1", paddingRight: 6, fontSize: 9.5, fontWeight: 800, color: "#64748b", letterSpacing: ".06em" }}>
                    CUES
                    <div style={{ fontFamily: "var(--font-caveat)", fontSize: 13, color: "#2563eb", fontWeight: 600, marginTop: 4 }}>Key ideas?</div>
                  </div>
                  <div style={{ fontSize: 9.5, fontWeight: 800, color: "#64748b", letterSpacing: ".06em" }}>
                    NOTES
                    <div style={{ fontFamily: "var(--font-caveat)", fontSize: 13.5, color: "#1e293b", fontWeight: 600, marginTop: 3 }}>Main concepts &amp; proofs</div>
                  </div>
                </div>
              )}
              {cur.name === "Whiteboard ∞" && (
                <div style={{ position: "absolute", inset: 0, display: "grid", placeItems: "center", opacity: 0.22 }}>
                  <InfinityIcon size={72} />
                </div>
              )}
            </motion.div>
          </AnimatePresence>
        </div>
        <div style={{ display: "flex", gap: 4 }}>
          {["Cornell", "Blueprint", "Legal", "Starry", "∞"].map((short, i) => (
            <button
              key={short}
              onClick={() => setIdx(i)}
              style={{
                flex: 1,
                fontSize: 10.5,
                fontWeight: 700,
                padding: "4px 4px",
                borderRadius: 7,
                background: idx === i ? "var(--violet)" : "#202127",
                color: idx === i ? "#fff" : "var(--muted)",
              }}
            >
              {short}
            </button>
          ))}
        </div>
      </div>
    </Card>
  );
}

// ---- 13. Pictures, Paste (⌘V), Crop (⇧C) & Softened Background Image ----
export function PicturesCropCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [cropped, setCropped] = useState(false);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setCropped((c) => !c), 2200);
    return () => clearInterval(t);
  }, [inView]);

  return (
    <Card>
      <CardHead
        kicker="Pictures & crop · ⇧C"
        title="Paste screenshots, crop & soften backgrounds."
        body="⌘V pastes images, ⇧C crops with corner handles, ⇧⌘M adds a picture as a new page, or set a photo as page background with a Soften % slider."
      />
      <div ref={ref} style={{ marginTop: 18, height: 186, borderRadius: 14, background: "#fbfbf9", display: "grid", placeItems: "center", position: "relative", overflow: "hidden" }}>
        <motion.div
          initial={{ width: 224, height: 142 }}
          animate={{ width: cropped ? 168 : 224, height: cropped ? 110 : 142 }}
          transition={{ duration: 0.65, ease: [0.22, 1, 0.36, 1] }}
          style={{
            borderRadius: 10,
            background: "linear-gradient(135deg, #312e81, #7c3aed 55%, #ec4899)",
            position: "relative",
            border: "2px solid #8b5cf6",
            display: "grid",
            placeItems: "center",
            color: "#fff",
            boxShadow: "0 12px 26px rgba(0,0,0,.22)",
          }}
        >
          <ImageIcon size={34} opacity={0.9} />
          {[
            { top: -4, left: -4 },
            { top: -4, right: -4 },
            { bottom: -4, left: -4 },
            { bottom: -4, right: -4 },
          ].map((pos, i) => (
            <span key={i} style={{ position: "absolute", width: 9, height: 9, borderRadius: 2, background: "#fff", border: "2px solid #7c3aed", ...pos }} />
          ))}
        </motion.div>
        <div style={{ position: "absolute", bottom: 10, left: 12, right: 12, display: "flex", justifyContent: "space-between", fontSize: 11.5, color: "#52525b" }}>
          <span style={{ display: "inline-flex", alignItems: "center", gap: 4, fontWeight: 600 }}>
            <Crop size={12} color="#7c3aed" /> {cropped ? "Done ↵" : "Drag handles to crop"}
          </span>
          <span>Soften bg</span>
        </div>
      </div>
    </Card>
  );
}

// ---- 14. Page Grid (⇧O), Pages Sidebar (⇧P) & Auto-Add on Scroll ----
export function PageGridCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [order, setOrder] = useState([1, 2, 3, 4]);
  const [active, setActive] = useState(3);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => {
      setOrder((o) => (o[0] === 1 ? [3, 1, 2, 4] : [1, 2, 3, 4]));
    }, 2600);
    return () => clearInterval(t);
  }, [inView]);

  const moveFront = (n: number) => {
    setActive(n);
    setOrder((o) => [n, ...o.filter((x) => x !== n)]);
  };

  const addPage = () => {
    setOrder((o) => (o.length >= 6 ? [1, 2, 3, 4] : [...o, o.length + 1]));
  };

  return (
    <Card>
      <CardHead
        kicker="Page grid (⇧O) & sidebar (⇧P)"
        title="Multi-select, stack & reorder pages."
        body="Click a page below to bring it first, or tap + Add. In dot!, drag stacked selections into order or scroll past the last page to add one."
      />
      <div ref={ref} style={{ marginTop: 18, height: 186, borderRadius: 14, background: "#141519", padding: 14, display: "flex", flexDirection: "column", justifyContent: "space-between" }}>
        <div style={{ display: "grid", gridTemplateColumns: `repeat(${order.length}, minmax(0,1fr))`, gap: 7, alignItems: "center", flex: 1 }}>
          {order.map((n) => (
            <motion.button
              key={n}
              layout
              onClick={() => moveFront(n)}
              whileHover={{ y: -3 }}
              transition={{ type: "spring", stiffness: 260, damping: 24 }}
              style={{
                aspectRatio: "3 / 4",
                borderRadius: 7,
                background: n === active ? "#fef3c7" : "#fbfbf9",
                border: n === active ? "2px solid var(--violet)" : "1px solid rgba(255,255,255,.15)",
                padding: 5,
                display: "flex",
                flexDirection: "column",
                justifyContent: "space-between",
                color: "#27272a",
                textAlign: "left",
                boxShadow: n === active ? "0 8px 20px rgba(139,92,246,.35)" : undefined,
              }}
            >
              <div style={{ display: "grid", gap: 3, width: "100%" }}>
                <span style={{ height: 3, width: "75%", borderRadius: 2, background: n === active ? "#d97706" : "#94a3b8" }} />
                <span style={{ height: 3, width: "55%", borderRadius: 2, background: "#cbd5e1" }} />
              </div>
              <span className="mono" style={{ fontSize: 10.5, fontWeight: 800, color: n === active ? "#7c3aed" : "#64748b" }}>
                p.{n}
              </span>
            </motion.button>
          ))}
        </div>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginTop: 8, fontSize: 11.5, color: "var(--muted)" }}>
          <span>Tap page to reorder</span>
          <button
            onClick={addPage}
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: 4,
              padding: "3px 9px",
              borderRadius: 999,
              background: "rgba(139,92,246,.2)",
              color: "#ddd6fe",
              fontSize: 11,
              fontWeight: 700,
            }}
          >
            <Plus size={12} /> {order.length >= 6 ? "Reset" : "Add page"}
          </button>
        </div>
      </div>
    </Card>
  );
}

// ---- 15. Clickable Links (⌘K) & Sticker Library (⇧K) ----
export function LinksStickersCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [stamped, setStamped] = useState(false);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setStamped((s) => !s), 2100);
    return () => clearInterval(t);
  }, [inView]);

  return (
    <Card>
      <CardHead
        kicker="Links (⌘K) & stickers (⇧K)"
        title="Clickable PDF links & sticker library."
        body="Link any item to a URL, mailto: or notebook page (⌘K) — clickable on the canvas and in exported PDFs. Save drawings with ☆ to reuse from Stickers."
      />
      <div ref={ref} style={{ marginTop: 18, height: 186, borderRadius: 14, background: "#fbfbf9", padding: 14, position: "relative", overflow: "hidden", display: "grid", gap: 10 }}>
        <motion.div
          animate={inView ? { borderColor: ["#7c3aed", "#ec4899", "#7c3aed"] } : {}}
          transition={{ duration: 2.4, repeat: Infinity }}
          style={{
            padding: "10px 12px",
            borderRadius: 10,
            background: "#ede9fe",
            border: "2px solid #7c3aed",
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            color: "#4c1d95",
          }}
        >
          <span style={{ fontWeight: 700, fontSize: 13 }}>Proof appendix</span>
          <span style={{ display: "inline-flex", alignItems: "center", gap: 4, fontSize: 11, fontWeight: 700, padding: "3px 8px", borderRadius: 999, background: "#7c3aed", color: "#fff" }}>
            Page 12 <ExternalLink size={10} />
          </span>
        </motion.div>

        <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: "8px 10px", borderRadius: 10, background: "#202127", color: "#eee" }}>
          <span style={{ display: "inline-flex", alignItems: "center", gap: 6, fontSize: 12 }}>
            <Sticker size={14} color="#a78bfa" /> Stickers · ⇧K
          </span>
          <motion.span
            initial={{ scale: 0.9, opacity: 0.6 }}
            animate={stamped ? { scale: [1, 1.35, 1], rotate: [0, -10, 0], opacity: 1 } : { scale: 0.9, opacity: 0.6 }}
            transition={{ duration: 0.45, ease: "easeOut" }}
            style={{ fontSize: 20 }}
          >
            ⭐
          </motion.span>
        </div>
      </div>
    </Card>
  );
}

// ---- 16. Export PDF (⌘E: All/Range/Skip blank, Header/Date/Page#, Quality + Live Size), PNG ZIP & Selection SVG/PNG ----
const QUALITIES = [
  { name: "Original", mb: 73, note: "Original photos · selectable PDF text" },
  { name: "Balanced", mb: 18, note: "150 DPI photos · crisp vector ink" },
  { name: "Small", mb: 6.4, note: "Compact for sharing & upload" },
];

export function ExportCard() {
  const ref = useRef<HTMLDivElement>(null);
  const sizeRef = useRef<HTMLSpanElement>(null);
  const numRef = useRef({ val: 18 });
  const inView = useInView(ref);
  const [q, setQ] = useState(1);
  const [skipBlank, setSkipBlank] = useState(true);
  const [pageNums, setPageNums] = useState(true);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setQ((v) => (v + 1) % QUALITIES.length), 2400);
    return () => clearInterval(t);
  }, [inView]);

  const targetMb = +(QUALITIES[q].mb * (skipBlank ? 0.92 : 1)).toFixed(1);

  useEffect(() => {
    const el = sizeRef.current;
    if (!el) return;
    const ctrl = animate(numRef.current.val, targetMb, {
      duration: 0.45,
      ease: "easeOut",
      onUpdate: (v) => {
        numRef.current.val = v;
        el.textContent = `${v.toFixed(targetMb < 10 ? 1 : 0)} MB`;
      },
    });
    return () => ctrl.stop();
  }, [targetMb]);

  const cur = QUALITIES[q];

  return (
    <Card span={2}>
      <div style={{ display: "grid", gridTemplateColumns: "minmax(0,1fr) minmax(0,1.2fr)", gap: 24, alignItems: "center" }} className="stack-sm">
        <CardHead
          kicker="Export · ⌘E"
          title="PDFs with live file size, PNG ZIP & SVG."
          body="Export All, Current or a Range (skipping blank pages), add header, date and page numbers, and preview the exact PDF size across Original / Balanced / Small — or export PNGs in a ZIP (1×/2×/3×) and selections as SVG or PNG."
        />
        <div ref={ref} style={{ padding: 14, borderRadius: 14, background: "#202127", border: "1px solid var(--line)", display: "grid", gap: 10 }}>
          <div style={{ display: "flex", gap: 5 }}>
            {QUALITIES.map((item, i) => (
              <button
                key={item.name}
                onClick={() => setQ(i)}
                style={{
                  flex: 1,
                  fontSize: 12,
                  fontWeight: 700,
                  padding: "6px 6px",
                  borderRadius: 8,
                  background: q === i ? "var(--violet)" : "#15161b",
                  color: q === i ? "#fff" : "var(--muted)",
                }}
              >
                {item.name}
              </button>
            ))}
          </div>
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", padding: "10px 12px", borderRadius: 10, background: "#141519" }}>
            <div>
              <div style={{ fontSize: 12.5, fontWeight: 700 }}>
                Lecture-Notes.pdf {skipBlank ? "· 58/63 p" : "· 63 p"}
              </div>
              <div style={{ fontSize: 11, color: "var(--faint)", marginTop: 2 }}>
                {cur.note} {pageNums ? "· Page #" : ""}
              </div>
            </div>
            <span ref={sizeRef} className="mono" style={{ fontSize: 17, fontWeight: 800, color: "var(--green)" }}>
              {targetMb} MB
            </span>
          </div>
          <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
            <button
              onClick={() => setSkipBlank((v) => !v)}
              style={{
                fontSize: 11,
                fontWeight: 600,
                padding: "4px 9px",
                borderRadius: 999,
                background: skipBlank ? "rgba(139,92,246,.22)" : "#16171c",
                color: skipBlank ? "#e9d5ff" : "var(--muted)",
              }}
            >
              Skip blank {skipBlank ? "✓" : ""}
            </button>
            <button
              onClick={() => setPageNums((v) => !v)}
              style={{
                fontSize: 11,
                fontWeight: 600,
                padding: "4px 9px",
                borderRadius: 999,
                background: pageNums ? "rgba(139,92,246,.22)" : "#16171c",
                color: pageNums ? "#e9d5ff" : "var(--muted)",
              }}
            >
              Page # &amp; date {pageNums ? "✓" : ""}
            </button>
          </div>
          <div style={{ display: "grid", gridTemplateColumns: "repeat(3, minmax(0,1fr))", gap: 6, fontSize: 11.5, color: "var(--muted)" }}>
            <span style={{ display: "inline-flex", alignItems: "center", justifyContent: "center", gap: 4, padding: "6px 6px", borderRadius: 8, background: "#16171c" }}>
              <FileArchive size={13} color="#a78bfa" /> PNG ZIP
            </span>
            <span style={{ display: "inline-flex", alignItems: "center", justifyContent: "center", gap: 4, padding: "6px 6px", borderRadius: 8, background: "#16171c" }}>
              <FileDown size={13} color="#ec4899" /> Sel SVG
            </span>
            <span style={{ display: "inline-flex", alignItems: "center", justifyContent: "center", gap: 4, padding: "6px 6px", borderRadius: 8, background: "#16171c" }}>
              <ImageIcon size={13} color="#22c55e" /> Copy PNG
            </span>
          </div>
        </div>
      </div>
    </Card>
  );
}
