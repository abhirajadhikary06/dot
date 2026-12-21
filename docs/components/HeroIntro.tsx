"use client";

import { motion } from "motion/react";
import { useEffect, useState } from "react";
import { AnimatedInk, WrittenText } from "./AnimatedInk";
import { INK } from "@/lib/ink";

// A real shape: sharp geometry, drawn on like a mouse is drawing it, then stays.
function DrawShape({ d, color, delay, dur }: { d: string; color: string; delay: number; dur: number }) {
  return (
    <g>
      <motion.path
        d={d}
        fill={color}
        stroke="none"
        initial={{ opacity: 0 }}
        animate={{ opacity: 0.1 }}
        transition={{ delay: delay + dur * 0.8, duration: 0.6 }}
      />
      <motion.path
        d={d}
        fill="none"
        stroke={color}
        strokeWidth={3}
        strokeLinejoin="round"
        initial={{ pathLength: 0 }}
        animate={{ pathLength: 1 }}
        transition={{ duration: dur, delay, ease: "easeInOut" }}
      />
    </g>
  );
}

// A mouse pointer that travels along the shape's path exactly while the
// shape is being drawn, then fades away (CSS keyframes in Hero.tsx).
function DrawCursor({ d, delay, dur }: { d: string; delay: number; dur: number }) {
  return (
    <g className="hero-cursor" style={{ animationDuration: `${dur}s`, animationDelay: `${delay}s` }}>
      <path d="M0 0 L0 20 L5.5 14.5 L10 24 L13.5 22 L9 13 L17 13 Z" fill="#fff" stroke="#0d0d10" strokeWidth="1.2" />
      <animateMotion dur={`${dur}s`} begin={`${delay}s`} path={d} fill="freeze" />
    </g>
  );
}

const BOX_A = "M1150 730 L1300 730 L1300 800 L1150 800 Z";
const BOX_B = "M1390 730 L1540 730 L1540 800 L1390 800 Z";
const CIRCLE = "M1175 880 A45 45 0 1 1 1265 880 A45 45 0 1 1 1175 880 Z";
const TRIANGLE = "M1390 840 L1500 840 L1445 940 Z";

// On page load: handwriting writes itself in the top-left; boxes, a circle
// and a triangle are drawn in the bottom-right, each with a mouse cursor.
// Everything plays once and STAYS on the page.
export default function HeroIntro() {
  const [reduced, setReduced] = useState(false);
  useEffect(() => {
    setReduced(window.matchMedia("(prefers-reduced-motion: reduce)").matches);
  }, []);
  const t = (s: number) => (reduced ? 0 : s);
  const dur = (s: number) => (reduced ? 0.01 : s);

  return (
    <svg
      className="hero-intro"
      viewBox="0 0 1600 1000"
      preserveAspectRatio="xMidYMid slice"
      aria-hidden
      style={{ position: "absolute", inset: 0, width: "100%", height: "100%", pointerEvents: "none" }}
    >
      {/* top-left: a stylus writes a word, underlines it, ticks a check */}
      <WrittenText x={90} y={250} text="Hello!" size={60} color="#eeedf5" delay={t(0.4)} duration={dur(1.0)} />
      <AnimatedInk ctrl={[[90, 275], [200, 285], [330, 272], [450, 280]]} penId="rainbow" rainbow scale={1.2} delay={t(1.5)} duration={dur(0.7)} />
      <AnimatedInk ctrl={[[90, 360], [102, 372], [130, 340]]} penId="fountain" color={INK.green} delay={t(2.3)} duration={dur(0.35)} steps={10} />
      <WrittenText x={150} y={372} text="draw with me" size={36} color="#9b9aab" delay={t(2.6)} duration={dur(0.9)} />

      {/* bottom-right: shapes are drawn one after another */}
      <DrawShape d={BOX_A} color="#a78bfa" delay={t(0.8)} dur={dur(1.0)} />
      <WrittenText x={1195} y={778} text="Idea" size={36} color="#c4b5fd" delay={t(1.6)} duration={dur(0.5)} />
      <AnimatedInk ctrl={[[1320, 765], [1370, 765]]} penId="fineliner" color="#9b9aab" delay={t(2.2)} duration={dur(0.35)} />
      <AnimatedInk ctrl={[[1360, 755], [1372, 765], [1360, 775]]} penId="fineliner" color="#9b9aab" delay={t(2.5)} duration={dur(0.2)} steps={8} />
      <DrawShape d={BOX_B} color="#f472b6" delay={t(2.9)} dur={dur(1.0)} />
      <WrittenText x={1428} y={778} text="Notes" size={36} color="#f9a8d4" delay={t(3.7)} duration={dur(0.5)} />
      <DrawShape d={CIRCLE} color="#22d3ee" delay={t(4.2)} dur={dur(1.0)} />
      <DrawShape d={TRIANGLE} color="#facc15" delay={t(5.4)} dur={dur(0.9)} />

      {/* cursors follow each shape while it is being drawn */}
      {!reduced && (
        <>
          <DrawCursor d={BOX_A} delay={t(0.8)} dur={dur(1.0)} />
          <DrawCursor d={BOX_B} delay={t(2.9)} dur={dur(1.0)} />
          <DrawCursor d={CIRCLE} delay={t(4.2)} dur={dur(1.0)} />
          <DrawCursor d={TRIANGLE} delay={t(5.4)} dur={dur(0.9)} />
        </>
      )}
    </svg>
  );
}
