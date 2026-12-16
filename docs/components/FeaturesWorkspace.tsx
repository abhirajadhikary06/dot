"use client";

import { AnimatePresence, motion, useInView } from "motion/react";
import { useEffect, useRef, useState } from "react";
import { Archive, ArrowLeftRight, CheckCircle2, Compass, DownloadCloud, FileText, FolderOpen, Keyboard, Moon, Pin, ShieldCheck, Sun, Trash2, WifiOff } from "lucide-react";
import { Card, CardHead } from "./FeatureShell";

// ---- 17. Home library: live previews, .dott/.xopp toggle, folders, #tags, pin, rename & Trash ----
const HOME_NOTES = [
  { id: "os", name: "OS-Midterm.dott", tag: "#cs", pages: "24 p", tint: "#ede9fe", ink: "#4c1d95" },
  { id: "calc", name: "Calculus-III.xopp", tag: "#math", pages: "41 p", tint: "#dcfce7", ink: "#14532d" },
  { id: "lab", name: "Physics-Lab.dott", tag: "#lab", pages: "12 p", tint: "#fef3c7", ink: "#78350f" },
];

export function HomeLibraryCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [pinned, setPinned] = useState("os");

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setPinned((p) => (p === "os" ? "calc" : "os")), 2400);
    return () => clearInterval(t);
  }, [inView]);

  const sorted = [...HOME_NOTES].sort((a, b) => (a.id === pinned ? -1 : b.id === pinned ? 1 : 0));

  return (
    <Card span={2}>
      <div style={{ display: "grid", gridTemplateColumns: "minmax(0,1fr) minmax(0,1.25fr)", gap: 24, alignItems: "center" }} className="stack-sm">
        <CardHead
          kicker="Home · ⌘H"
          title="Every notebook as a live card."
          body="Browse folders, switch .dott or .xopp for new notebooks, sort Recent or A–Z, filter by #tags, pin (P), rename (R), duplicate (D), show in folder (I), or move to Trash."
        />
        <div ref={ref} style={{ borderRadius: 14, background: "#14151a", border: "1px solid var(--line)", padding: 14 }}>
          <div style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 11.5, color: "var(--muted)", marginBottom: 12, flexWrap: "wrap" }}>
            <FolderOpen size={13} color="#a78bfa" />
            <span>~/Documents/dot</span>
            <span>›</span>
            <span style={{ color: "#fff", fontWeight: 600 }}>Semester 4</span>
            <span style={{ marginLeft: "auto", display: "inline-flex", gap: 5 }}>
              {["#cs", "#math"].map((tag, i) => (
                <span
                  key={tag}
                  style={{
                    padding: "2px 7px",
                    borderRadius: 999,
                    background: i === (pinned === "calc" ? 1 : 0) ? "rgba(139,92,246,.24)" : "#22232a",
                    color: i === (pinned === "calc" ? 1 : 0) ? "#e9d5ff" : "var(--muted)",
                    fontSize: 10.5,
                  }}
                >
                  {tag}
                </span>
              ))}
            </span>
          </div>
          <div style={{ display: "grid", gridTemplateColumns: "repeat(3, minmax(0,1fr))", gap: 10 }}>
            {sorted.map((n) => {
              const isPin = n.id === pinned;
              return (
                <motion.div
                  key={n.id}
                  layout
                  transition={{ type: "spring", stiffness: 260, damping: 24 }}
                  style={{
                    borderRadius: 10,
                    background: "#1e1f25",
                    border: isPin ? "1px solid rgba(139,92,246,.7)" : "1px solid rgba(255,255,255,.06)",
                    padding: 8,
                  }}
                >
                  <div style={{ height: 64, borderRadius: 6, background: n.tint, padding: 7, position: "relative" }}>
                    <div style={{ fontFamily: "var(--font-caveat)", fontSize: 15, color: n.ink, fontWeight: 700 }}>{n.name.split("-")[0]}</div>
                    {isPin && (
                      <span style={{ position: "absolute", top: 5, right: 5, width: 18, height: 18, borderRadius: "50%", background: "var(--violet)", color: "#fff", display: "grid", placeItems: "center" }}>
                        <Pin size={10} />
                      </span>
                    )}
                  </div>
                  <div style={{ fontSize: 11.5, fontWeight: 700, marginTop: 7, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{n.name}</div>
                  <div style={{ display: "flex", justifyContent: "space-between", fontSize: 10.5, color: "var(--faint)", marginTop: 2 }}>
                    <span>{n.tag}</span>
                    <span>{n.pages}</span>
                  </div>
                </motion.div>
              );
            })}
          </div>
          <div style={{ display: "flex", justifyContent: "space-between", marginTop: 10, fontSize: 11, color: "var(--faint)" }}>
            <span>.dott | .xopp · Recent | A–Z</span>
            <span style={{ display: "inline-flex", alignItems: "center", gap: 4 }}>
              <Trash2 size={11} /> Safe Trash
            </span>
          </div>
        </div>
      </div>
    </Card>
  );
}

// ---- 18. Five Handwriting Fonts + Sans/Serif/Mono ----
const FONTS = [
  { name: "Shantell Sans", css: "var(--font-shantell)" },
  { name: "Caveat", css: "var(--font-caveat)" },
  { name: "Kalam", css: "var(--font-kalam)" },
  { name: "Patrick Hand", css: "var(--font-patrick)" },
  { name: "Indie Flower · + Sans/Serif/Mono", css: "var(--font-caveat)" },
];

export function FontsCard() {
  const [i, setI] = useState(0);
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setI((v) => (v + 1) % FONTS.length), 1750);
    return () => clearInterval(t);
  }, [inView]);
  return (
    <Card>
      <CardHead
        kicker="Handwriting fonts"
        title="Type, and it still looks written."
        body="Five bundled handwriting fonts (Shantell Sans, Caveat, Kalam, Patrick Hand, Indie Flower) plus Sans, Serif & Mono — embedded in every PDF."
      />
      <div
        ref={ref}
        style={{
          marginTop: 18,
          height: 156,
          borderRadius: 14,
          background: "#fbfbf9",
          display: "grid",
          placeItems: "center",
          position: "relative",
          overflow: "hidden",
          padding: "0 12px",
        }}
      >
        <AnimatePresence mode="wait" initial={false}>
          <motion.div
            key={i}
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -10 }}
            transition={{ duration: 0.3 }}
            style={{ fontFamily: FONTS[i].css, fontSize: 33, color: "#1c1c22", textAlign: "center", lineHeight: 1.1 }}
          >
            Meeting at 4 pm ✎
            <div style={{ fontFamily: "var(--font-inter)", fontSize: 11.5, color: "#71717a", marginTop: 8 }}>{FONTS[i].name}</div>
          </motion.div>
        </AnimatePresence>
      </div>
    </Card>
  );
}

// ---- 19. Light & Dark themes (⇧⌘D), 6 accents & Interface size ----
const ACCENTS = ["#8b5cf6", "#2f7be8", "#2a9160", "#d2691a", "#d9434a", "#cf4296"];

export function ThemesCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [light, setLight] = useState(false);
  const [acc, setAcc] = useState(0);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => {
      setAcc((a) => (a + 1) % ACCENTS.length);
      setLight((l) => !l);
    }, 2200);
    return () => clearInterval(t);
  }, [inView]);

  const activeAccent = acc === 0 ? (light ? "#0c7c73" : "#8b5cf6") : ACCENTS[acc];

  return (
    <Card>
      <CardHead
        kicker="Themes · ⇧⌘D"
        title="Dark desk or warm cream light."
        body="Switch between Dark and Warm Cream Light (⇧⌘D), pick from 6 accents, scale the UI (Small / Normal / Large), and toggle Animations or Keep buttons in view."
      />
      <div
        ref={ref}
        onClick={() => setLight((l) => !l)}
        style={{
          marginTop: 18,
          height: 158,
          borderRadius: 14,
          padding: 14,
          cursor: "pointer",
          background: light ? "#f3f0e2" : "#141519",
          color: light ? "#23281f" : "#eeedf5",
          border: light ? "1px solid #d8d5c0" : "1px solid rgba(255,255,255,.08)",
          transition: "background .45s ease, color .45s ease",
          display: "flex",
          flexDirection: "column",
          justifyContent: "space-between",
        }}
      >
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
          <span style={{ display: "inline-flex", alignItems: "center", gap: 6, fontSize: 12, fontWeight: 700 }}>
            {light ? <Sun size={14} color="#0c7c73" /> : <Moon size={14} color="#a78bfa" />}
            {light ? "Warm Cream Light" : "Midnight Dark"}
          </span>
          <span style={{ fontSize: 11, padding: "2px 8px", borderRadius: 999, background: activeAccent, color: "#fff", fontWeight: 700 }}>
            Normal UI
          </span>
        </div>
        <div style={{ display: "flex", gap: 7, alignItems: "center" }}>
          {ACCENTS.map((c, idx) => {
            const swatch = idx === 0 ? (light ? "#0c7c73" : "#8b5cf6") : c;
            return (
              <motion.button
                key={idx}
                aria-label={`Accent ${idx + 1}`}
                onClick={(e) => {
                  e.stopPropagation();
                  setAcc(idx);
                }}
                animate={{ scale: acc === idx ? 1.25 : 1 }}
                style={{
                  width: 18,
                  height: 18,
                  borderRadius: "50%",
                  background: swatch,
                  boxShadow: acc === idx ? `0 0 0 2px ${light ? "#f3f0e2" : "#141519"}, 0 0 0 4px ${swatch}` : undefined,
                }}
              />
            );
          })}
          <span style={{ marginLeft: "auto", fontSize: 10.5, opacity: 0.65 }}>click to toggle</span>
        </div>
      </div>
    </Card>
  );
}

// ---- 20. Customisable Shortcuts (?) & Clash Swap ----
export function ShortcutsCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [swapped, setSwapped] = useState(false);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setSwapped((s) => !s), 2400);
    return () => clearInterval(t);
  }, [inView]);

  return (
    <Card>
      <CardHead
        kicker="Shortcuts · ?"
        title="Rebind any key, swap clashes cleanly."
        body="Search every shortcut on one sheet. Click to record a new key — reserved OS keys are protected, and clashes offer Swap or Take over."
      />
      <div ref={ref} style={{ marginTop: 18, padding: 14, borderRadius: 14, background: "#14151a", border: "1px solid var(--line)", display: "grid", gap: 9 }}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", padding: "8px 10px", borderRadius: 9, background: "#1f2027", fontSize: 13 }}>
          <span>Graph of a formula</span>
          <motion.kbd key={`g-${swapped}`} initial={{ scale: 0.85, rotateX: -60 }} animate={{ scale: 1, rotateX: 0 }} transition={{ duration: 0.28 }} style={{ background: swapped ? "var(--violet)" : "#2a2b31" }}>
            {swapped ? "G" : "⇧G"}
          </motion.kbd>
        </div>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", padding: "8px 10px", borderRadius: 9, background: "#1f2027", fontSize: 13 }}>
          <span>Pan</span>
          <motion.kbd key={`p-${swapped}`} initial={{ scale: 0.85, rotateX: -60 }} animate={{ scale: 1, rotateX: 0 }} transition={{ duration: 0.28 }}>
            {swapped ? "⇧G" : "G"}
          </motion.kbd>
        </div>
        <button
          onClick={() => setSwapped((s) => !s)}
          style={{
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            gap: 6,
            fontSize: 11.5,
            color: "#c4b5fd",
            padding: "5px 8px",
            borderRadius: 8,
            background: "rgba(139,92,246,.14)",
          }}
        >
          <Keyboard size={13} />
          <ArrowLeftRight size={12} />
          <span>{swapped ? "Swapped cleanly ✓ (click to swap)" : "Clash caught → Swap keys"}</span>
        </button>
      </div>
    </Card>
  );
}

// ---- 21. Yours, offline: plain files & configurable autosave ----
export function FilesCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setSaved((s) => !s), 2200);
    return () => clearInterval(t);
  }, [inView]);

  return (
    <Card>
      <CardHead
        kicker="Yours, offline"
        title="Plain files, in a folder you choose."
        body="No account needed. Autosaves snapshots in the background (10 s, 20 s or 1 min). Opens & saves .xopp or self-contained .dott."
      />
      <div ref={ref} style={{ marginTop: 18, display: "grid", gap: 7 }}>
        {[
          { icon: <FileText size={15} />, name: "Compiler-Design.dott", meta: "63 p · 2.1 MB" },
          { icon: <FileText size={15} />, name: "lecture-07.xopp", meta: "Xournal++ · 15 p" },
          { icon: <FolderOpen size={15} />, name: "~/Documents/dot", meta: "18 notebooks" },
          { icon: <WifiOff size={15} />, name: saved ? "Snapshot autosaved ✓" : "Works with Wi-Fi off", meta: "10s · 20s · 1m" },
        ].map((f, i) => (
          <motion.div
            key={f.name}
            initial={{ opacity: 0, x: -12 }}
            whileInView={{ opacity: 1, x: 0 }}
            viewport={{ once: true }}
            transition={{ delay: i * 0.06 }}
            style={{ display: "flex", alignItems: "center", gap: 9, padding: "8px 11px", borderRadius: 9, background: "#202127", fontSize: 13 }}
          >
            <span style={{ color: i === 3 && saved ? "var(--green)" : "var(--violet-2)" }}>{f.icon}</span>
            <span style={{ flex: 1, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>{f.name}</span>
            <span style={{ color: "var(--faint)", fontSize: 11.5 }}>{f.meta}</span>
          </motion.div>
        ))}
      </div>
    </Card>
  );
}

// ---- 22. One-click .zip Backup, Start with Last Notebook & Open Recent ----
export function BackupDataCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [step, setStep] = useState(0); // 0 ready, 1 zipping, 2 backed up

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setStep((s) => (s + 1) % 3), 1900);
    return () => clearInterval(t);
  }, [inView]);

  return (
    <Card>
      <CardHead
        kicker="Backup & startup"
        title="One-click .zip backup of all notebooks."
        body="Back up your entire notebook folder into a single .zip file, open recent notebooks from the menu, or start straight in your last notebook."
      />
      <div ref={ref} style={{ marginTop: 18, padding: 14, borderRadius: 14, background: "#14151a", border: "1px solid var(--line)", display: "grid", gap: 10 }}>
        <div style={{ display: "flex", alignItems: "center", gap: 9, fontSize: 13, fontWeight: 700 }}>
          <Archive size={16} color={step === 2 ? "#22c55e" : "#a78bfa"} />
          <span>{step === 0 ? "18 files · 42 MB" : step === 1 ? "Writing dot backup.zip…" : "Backed up 18 files ✓"}</span>
        </div>
        <div style={{ height: 7, borderRadius: 4, background: "#23242b", overflow: "hidden" }}>
          <motion.div
            initial={{ width: "18%" }}
            animate={{ width: step === 0 ? "18%" : step === 1 ? "68%" : "100%" }}
            transition={{ duration: 0.55 }}
            style={{ height: "100%", borderRadius: 4, background: step === 2 ? "#22c55e" : "var(--grad)" }}
          />
        </div>
        <div style={{ display: "flex", justifyContent: "space-between", fontSize: 11.5, color: "var(--muted)" }}>
          <span>Start with: Last notebook</span>
          <span>Open Recent</span>
        </div>
      </div>
    </Card>
  );
}

// ---- 23. In-app SHA-256 Verified Self-Update ----
export function AutoUpdateCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [stage, setStage] = useState(0);

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setStage((s) => (s + 1) % 3), 1800);
    return () => clearInterval(t);
  }, [inView]);

  return (
    <Card>
      <CardHead
        kicker="Self-updating"
        title="One-click updates, SHA-256 checked."
        body="Checks GitHub Releases (daily or on demand, nothing downloaded without asking), verifies SHA-256, and installs on Mac, Windows, Linux & Android."
      />
      <div ref={ref} style={{ marginTop: 18, padding: 14, borderRadius: 14, background: "#14151a", border: "1px solid var(--line)", display: "grid", gap: 10 }}>
        <div style={{ display: "flex", alignItems: "center", gap: 9, fontSize: 13, fontWeight: 700 }}>
          {stage === 2 ? <CheckCircle2 size={16} color="#22c55e" /> : <DownloadCloud size={16} color="#a78bfa" />}
          <span>{stage === 0 ? "Checking GitHub Releases…" : stage === 1 ? "Downloading 15.3 MB…" : "SHA-256 verified · Ready!"}</span>
        </div>
        <div style={{ height: 8, borderRadius: 4, background: "#23242b", overflow: "hidden" }}>
          <motion.div
            initial={{ width: "25%" }}
            animate={{ width: stage === 0 ? "25%" : stage === 1 ? "72%" : "100%" }}
            transition={{ duration: 0.6, ease: [0.22, 1, 0.36, 1] }}
            style={{ height: "100%", borderRadius: 4, background: stage === 2 ? "#22c55e" : "var(--grad)" }}
          />
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: 6, fontSize: 11.5, color: "var(--muted)" }}>
          <ShieldCheck size={13} color="#22c55e" />
          <span className="mono">sha256 verified</span>
        </div>
      </div>
    </Card>
  );
}

// ---- 24. Interactive Spotlight Guided Tours (Home & Notebook) ----
export function GuidedTourCard() {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref);
  const [spot, setSpot] = useState(0);
  const spots = [
    { label: "2/10 · Your tools", left: "14%", top: "14%", w: "72%", h: "24%" },
    { label: "4/10 · Favourite pens 1–8", left: "10%", top: "48%", w: "44%", h: "26%" },
    { label: "9/10 · Zoom & pressure", left: "54%", top: "68%", w: "38%", h: "22%" },
  ];

  useEffect(() => {
    if (!inView) return;
    const t = setInterval(() => setSpot((s) => (s + 1) % spots.length), 1900);
    return () => clearInterval(t);
  }, [inView, spots.length]);

  const cur = spots[spot];

  return (
    <Card>
      <CardHead
        kicker="Guided tours"
        title="Learn Home & the editor in a minute."
        body="A spotlight glides from control to control while the page stays live to scribble on underneath. Replay “Take the tour” anytime."
      />
      <div ref={ref} style={{ marginTop: 18, height: 152, borderRadius: 14, background: "#14151a", position: "relative", overflow: "hidden", border: "1px solid var(--line)" }}>
        <div style={{ position: "absolute", left: "18%", top: "18%", right: "18%", height: 18, borderRadius: 9, background: "#2a2b34" }} />
        <div style={{ position: "absolute", left: "14%", top: "53%", width: "36%", height: 20, borderRadius: 8, background: "#2a2b34" }} />
        <div style={{ position: "absolute", right: "10%", bottom: "14%", width: "32%", height: 18, borderRadius: 8, background: "#2a2b34" }} />
        <motion.div
          animate={{ left: cur.left, top: cur.top, width: cur.w, height: cur.h }}
          transition={{ type: "spring", stiffness: 220, damping: 22 }}
          style={{
            position: "absolute",
            borderRadius: 10,
            border: "2px solid #a78bfa",
            boxShadow: "0 0 0 999px rgba(10,10,14,.55), 0 0 20px rgba(139,92,246,.5)",
            pointerEvents: "none",
          }}
        />
        <div style={{ position: "absolute", left: 10, bottom: 10, display: "inline-flex", alignItems: "center", gap: 6, padding: "4px 10px", borderRadius: 999, background: "#22232b", fontSize: 11.5, color: "#e9d5ff" }}>
          <Compass size={12} color="#a78bfa" /> {cur.label}
        </div>
      </div>
    </Card>
  );
}
