"use client";

import { useEffect, useRef, useState } from "react";
import * as THREE from "three";

export type Formula3D = "sincos" | "paraboloid" | "dome" | "helix";

export const FORMULAS_3D: { id: Formula3D; label: string; expr: string }[] = [
  { id: "sincos", label: "sin(x)cos(y)", expr: "z = sin(x)·cos(y)" },
  { id: "paraboloid", label: "x² + y²", expr: "z = (x² + y²) / 6" },
  { id: "dome", label: "Hemisphere", expr: "z = √(9 − x² − y²)" },
  { id: "helix", label: "3D Curve", expr: "(cos 3t, sin 3t, t)" },
];

export default function ThreeGraph3D({ formula }: { formula: Formula3D }) {
  const hostRef = useRef<HTMLDivElement>(null);
  const [fallback, setFallback] = useState(false);

  useEffect(() => {
    const host = hostRef.current;
    if (!host) return;

    let renderer: THREE.WebGLRenderer;
    try {
      renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true, powerPreference: "low-power" });
    } catch {
      setFallback(true);
      return;
    }

    const w = host.clientWidth || 320;
    const h = host.clientHeight || 200;
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    renderer.setSize(w, h);
    host.innerHTML = "";
    host.appendChild(renderer.domElement);

    const scene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(38, w / h, 0.1, 100);
    camera.position.set(0, 3.8, 7.6);
    camera.lookAt(0, 0, 0);

    const root = new THREE.Group();
    root.rotation.x = 0.48;
    root.rotation.y = -0.62;
    scene.add(root);

    // Subtle 3D bounding axes box (as in dot!'s 3D graph plotter)
    const boxGeo = new THREE.BoxGeometry(4.4, 2.6, 4.4);
    const edges = new THREE.EdgesGeometry(boxGeo);
    const boxLine = new THREE.LineSegments(
      edges,
      new THREE.LineBasicMaterial({ color: 0x94a3b8, transparent: true, opacity: 0.45 }),
    );
    root.add(boxLine);

    if (formula === "helix") {
      const pts: THREE.Vector3[] = [];
      for (let i = 0; i <= 220; i++) {
        const t = -3.2 + (6.4 * i) / 220;
        pts.push(new THREE.Vector3(Math.cos(3 * t) * 1.45, t * 0.36, Math.sin(3 * t) * 1.45));
      }
      const tubeGeo = new THREE.TubeGeometry(new THREE.CatmullRomCurve3(pts), 180, 0.075, 10, false);
      const tubeMat = new THREE.MeshNormalMaterial();
      root.add(new THREE.Mesh(tubeGeo, tubeMat));
    } else {
      const segs = 34;
      const size = 4.2;
      const geo = new THREE.PlaneGeometry(size, size, segs, segs);
      geo.rotateX(-Math.PI / 2);

      const pos = geo.attributes.position;
      const colors = new Float32Array(pos.count * 3);
      const cLow = new THREE.Color("#2563eb");
      const cMid = new THREE.Color("#8b5cf6");
      const cHigh = new THREE.Color("#ec4899");
      const tmp = new THREE.Color();

      for (let i = 0; i < pos.count; i++) {
        const vx = pos.getX(i) * 1.35;
        const vz = pos.getZ(i) * 1.35;
        let vy = 0;
        if (formula === "sincos") {
          vy = Math.sin(vx) * Math.cos(vz) * 0.95;
        } else if (formula === "paraboloid") {
          vy = ((vx * vx + vz * vz) / 9 - 0.85) * 0.9;
        } else {
          const r2 = 9 - (vx * vx + vz * vz);
          vy = (r2 > 0 ? Math.sqrt(r2) * 0.55 : 0) - 0.65;
        }
        pos.setY(i, vy);
        const t = THREE.MathUtils.clamp((vy + 1.0) / 2.0, 0, 1);
        if (t < 0.5) tmp.lerpColors(cLow, cMid, t * 2);
        else tmp.lerpColors(cMid, cHigh, (t - 0.5) * 2);
        colors[i * 3] = tmp.r;
        colors[i * 3 + 1] = tmp.g;
        colors[i * 3 + 2] = tmp.b;
      }
      geo.setAttribute("color", new THREE.BufferAttribute(colors, 3));
      geo.computeVertexNormals();

      const surfMat = new THREE.MeshBasicMaterial({
        vertexColors: true,
        side: THREE.DoubleSide,
        transparent: true,
        opacity: 0.84,
      });
      root.add(new THREE.Mesh(geo, surfMat));

      const wireMat = new THREE.MeshBasicMaterial({
        color: 0x1e1b4b,
        wireframe: true,
        transparent: true,
        opacity: 0.22,
      });
      root.add(new THREE.Mesh(geo, wireMat));
    }

    // Drag to rotate + gentle idle spin when not dragging
    let dragging = false;
    let lx = 0,
      ly = 0;
    let vx = 0,
      vy = 0;
    let visible = true;

    const onDown = (e: PointerEvent) => {
      dragging = true;
      lx = e.clientX;
      ly = e.clientY;
      host.setPointerCapture(e.pointerId);
    };
    const onMove = (e: PointerEvent) => {
      if (!dragging) return;
      const dx = e.clientX - lx;
      const dy = e.clientY - ly;
      lx = e.clientX;
      ly = e.clientY;
      vy = dx * 0.012;
      vx = dy * 0.012;
      root.rotation.y += vy;
      root.rotation.x = THREE.MathUtils.clamp(root.rotation.x + vx, -1.2, 1.35);
    };
    const onUp = () => {
      dragging = false;
    };

    host.addEventListener("pointerdown", onDown);
    host.addEventListener("pointermove", onMove);
    host.addEventListener("pointerup", onUp);
    host.addEventListener("pointercancel", onUp);

    const io = new IntersectionObserver((entries) => {
      visible = entries[0]?.isIntersecting ?? true;
    });
    io.observe(host);

    const ro = new ResizeObserver(() => {
      const nw = host.clientWidth || 320;
      const nh = host.clientHeight || 200;
      camera.aspect = nw / nh;
      camera.updateProjectionMatrix();
      renderer.setSize(nw, nh);
    });
    ro.observe(host);

    let raf = 0;
    const tick = () => {
      raf = requestAnimationFrame(tick);
      if (!visible) return;
      if (!dragging) {
        root.rotation.y += 0.0045 + vy * 0.92;
        root.rotation.x = THREE.MathUtils.clamp(root.rotation.x + vx * 0.92, -1.2, 1.35);
        vx *= 0.92;
        vy *= 0.92;
      }
      renderer.render(scene, camera);
    };
    tick();

    return () => {
      cancelAnimationFrame(raf);
      io.disconnect();
      ro.disconnect();
      host.removeEventListener("pointerdown", onDown);
      host.removeEventListener("pointermove", onMove);
      host.removeEventListener("pointerup", onUp);
      host.removeEventListener("pointercancel", onUp);
      renderer.dispose();
    };
  }, [formula]);

  if (fallback) {
    return (
      <div style={{ height: 185, display: "grid", placeItems: "center", color: "#4f46e5", fontSize: 13, fontWeight: 700 }}>
        3D Preview ({FORMULAS_3D.find((f) => f.id === formula)?.expr})
      </div>
    );
  }

  return (
    <div style={{ position: "relative", height: 185, width: "100%" }}>
      <div ref={hostRef} style={{ width: "100%", height: "100%", cursor: "grab", touchAction: "none" }} />
      <span style={{ position: "absolute", right: 8, bottom: 6, fontSize: 10.5, color: "#64748b", pointerEvents: "none" }}>
        drag to rotate 3D ↻
      </span>
    </div>
  );
}
