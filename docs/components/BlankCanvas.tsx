"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Eraser, Trash2, Undo2 } from "lucide-react";
import { drawStroke, INK, type Pt, type Stroke } from "@/lib/ink";

const COLORS = [INK.blue, INK.violet, INK.pink, INK.orange, INK.green, INK.teal];

// A blank, writable dot! page. Draw with a mouse or pen; fingers scroll the page.
export default function BlankCanvas() {
  const paper = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);
  const [color, setColor] = useState<string>(INK.violet);
  const [eraser, setEraser] = useState(false);
  const [strokes, setStrokes] = useState<Stroke[]>([]);
  const live = useRef<Stroke | null>(null);
  const last = useRef<{ x: number; y: number; t: number; p: number } | null>(null);

  const redraw = useCallback(() => {
    const c = canvas.current;
    if (!c) return;
    const ctx = c.getContext("2d")!;
    const dpr = window.devicePixelRatio || 1;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, c.width, c.height);
    for (const s of strokes) drawStroke(ctx, s);
    if (live.current) drawStroke(ctx, live.current, false);
  }, [strokes]);

  useEffect(() => {
    const c = canvas.current;
    const p = paper.current;
    if (!c || !p) return;
    const fit = () => {
      const r = p.getBoundingClientRect();
      const dpr = window.devicePixelRatio || 1;
      c.width = Math.round(r.width * dpr);
      c.height = Math.round(r.height * dpr);
      c.style.width = `${r.width}px`;
      c.style.height = `${r.height}px`;
      redraw();
    };
    fit();
    const ro = new ResizeObserver(fit);
    ro.observe(p);
    return () => ro.disconnect();
  }, [redraw]);
  useEffect(() => { redraw(); }, [redraw]);

  const point = (e: React.PointerEvent): Pt => {
    const r = paper.current!.getBoundingClientRect();
    const x = e.clientX - r.left;
    const y = e.clientY - r.top;
    const t = performance.now();
    let p = 0.5;
    if (e.pointerType === "pen" && e.pressure > 0) p = e.pressure;
    else if (last.current) {
      // no stylus: faster strokes come out thinner, like a real nib
      const v = Math.hypot(x - last.current.x, y - last.current.y) / Math.max(1, t - last.current.t);
      p = last.current.p * 0.7 + Math.max(0.22, Math.min(1, 1.05 - v * 0.35)) * 0.3;
    }
    last.current = { x, y, t, p };
    return [x, y, p];
  };

  const eraseAt = (x: number, y: number) => {
    const r = 14;
    setStrokes((ss) => {
      const keep = ss.filter((s) => !s.points.some((q) => Math.hypot(q[0] - x, q[1] - y) < r));
      return keep.length === ss.length ? ss : keep;
    });
  };

  const onDown = (e: React.PointerEvent) => {
    if (e.button !== 0 || e.pointerType === "touch") return; // fingers scroll, mice and pens draw
    (e.target as Element).setPointerCapture(e.pointerId);
    last.current = null;
    const pt = point(e);
    if (eraser) {
      eraseAt(pt[0], pt[1]);
      return;
    }
    live.current = { pen: "fountain", color, points: [pt], scale: 1.6, seed: Math.floor(Math.random() * 1e6) };
    redraw();
  };
  const onMove = (e: React.PointerEvent) => {
    if (eraser && e.buttons === 1 && e.pointerType !== "touch") {
      const pt = point(e);
      eraseAt(pt[0], pt[1]);
      return;
    }
    if (!live.current) return;
    const events = (e.nativeEvent as PointerEvent).getCoalescedEvents?.() ?? [e.nativeEvent];
    for (const ce of events) live.current.points.push(point(ce as unknown as React.PointerEvent));
    redraw();
  };
  const onUp = () => {
    const s = live.current;
    live.current = null;
    if (!s || s.points.length < 2) { redraw(); return; }
    setStrokes((ss) => [...ss, s]);
  };

  const toolBtn = (active: boolean, onClick: () => void, icon: React.ReactNode, label: string) => (
    <button
      key={label}
      type="button"
      onClick={onClick}
      aria-label={label}
      title={label}
      style={{
        width: 34, height: 34, borderRadius: 9, display: "grid", placeItems: "center", cursor: "pointer",
        background: active ? "var(--violet)" : "transparent", color: active ? "#fff" : "#d8d7e0", border: "none",
      }}
    >
      {icon}
    </button>
  );

  return (
    <div
      ref={paper}
      style={{
        position: "absolute", inset: 0,
        backgroundColor: "#141419",
        backgroundImage: "radial-gradient(rgba(255,255,255,.09) 1px, transparent 1px)",
        backgroundSize: "28px 28px",
      }}
    >
      <canvas
        ref={canvas}
        style={{ position: "absolute", inset: 0, cursor: eraser ? "cell" : "crosshair" }}
        onPointerDown={onDown}
        onPointerMove={onMove}
        onPointerUp={onUp}
        onPointerLeave={onUp}
      />
      <div
        style={{
          position: "absolute", bottom: 20, left: "50%", transform: "translateX(-50%)", zIndex: 3,
          display: "flex", alignItems: "center", gap: 8, padding: 8, borderRadius: 14,
          background: "#26272c", boxShadow: "0 8px 24px rgba(0,0,0,.45), inset 0 0 0 1px rgba(255,255,255,.06)",
        }}
      >
        {COLORS.map((c) => (
          <button
            key={c}
            type="button"
            aria-label="Pen color"
            onClick={() => { setColor(c); setEraser(false); }}
            style={{
              width: 24, height: 24, borderRadius: "50%", background: c, cursor: "pointer", padding: 0,
              border: !eraser && color === c ? "2px solid #fff" : "2px solid rgba(255,255,255,.15)",
            }}
          />
        ))}
        <div style={{ width: 1, height: 24, background: "rgba(255,255,255,.15)", margin: "0 4px" }} />
        {toolBtn(eraser, () => setEraser((v) => !v), <Eraser size={17} />, "Eraser")}
        {toolBtn(false, () => setStrokes((ss) => ss.slice(0, -1)), <Undo2 size={17} />, "Undo")}
        {toolBtn(false, () => setStrokes([]), <Trash2 size={17} />, "Clear page")}
      </div>
    </div>
  );
}
