"use client";

import { AnimatePresence, motion, useMotionValueEvent, useScroll } from "motion/react";
import { useEffect, useState } from "react";
import { Download, Menu, X } from "lucide-react";
import { DOWNLOADS } from "@/lib/data";
import { Logo, Wordmark, useOS } from "./ui";

const LINKS = [
  { label: "Use cases", href: "#use-cases" },
  { label: "Features", href: "#features" },
  { label: "What's new", href: "#new" },
  { label: "Analytics", href: "#analytics" },
  { label: "Leaderboard", href: "#leaderboard" },
  { label: "Performance", href: "#performance" },
  { label: "Compare", href: "#compare" },
];

export default function Nav() {
  const os = useOS();
  const best = DOWNLOADS.find((d) => d.os === (os ?? "mac")) ?? DOWNLOADS[0];
  const { scrollY } = useScroll();
  const [hidden, setHidden] = useState(true);
  const [open, setOpen] = useState(false);

  // No header at the very top of the page — it slides in once you scroll.
  useEffect(() => { setHidden(window.scrollY < 120); }, []);

  useMotionValueEvent(scrollY, "change", (y) => {
    setHidden(y < 120);
    if (y < 120) setOpen(false);
  });

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open]);

  return (
    <motion.div
      className="nav-shell"
      initial={{ y: -80, opacity: 0, x: "-50%" }}
      animate={{ y: hidden ? -100 : 0, opacity: 1, x: "-50%" }}
      transition={{ duration: 0.4, ease: [0.22, 1, 0.36, 1] }}
    >
      <nav className="nav" aria-label="Primary">
        <a href="#" onClick={() => setOpen(false)} style={{ display: "flex", alignItems: "center", gap: 10 }} aria-label="dot! home">
          <Logo size={28} />
          <Wordmark size={21} />
        </a>
        <div className="links">
          {LINKS.map((l) => (
            <a key={l.href} href={l.href}>
              {l.label}
            </a>
          ))}
        </div>
        <div style={{ flex: 1 }} />
        <a className="btn btn-primary nav-dl" href={best.href}>
          <Download size={16} /> <span className="nav-dl-txt">Download</span>
        </a>
        <button
          className="nav-burger"
          onClick={() => setOpen((o) => !o)}
          aria-label={open ? "Close menu" : "Open menu"}
          aria-expanded={open}
        >
          {open ? <X size={19} /> : <Menu size={19} />}
        </button>
      </nav>

      <AnimatePresence>
        {open && (
          <motion.div
            className="nav-drawer"
            initial={{ opacity: 0, y: -8, scale: 0.98 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: -8, scale: 0.98 }}
            transition={{ duration: 0.2, ease: [0.22, 1, 0.36, 1] }}
          >
            <div className="nav-drawer-links">
              {LINKS.map((l) => (
                <a key={l.href} href={l.href} onClick={() => setOpen(false)}>
                  {l.label}
                </a>
              ))}
            </div>
            <a
              className="btn btn-primary"
              href={best.href}
              onClick={() => setOpen(false)}
              style={{ width: "100%", justifyContent: "center", marginTop: 8, height: 42 }}
            >
              <Download size={16} /> Download dot!
            </a>
          </motion.div>
        )}
      </AnimatePresence>
    </motion.div>
  );
}
