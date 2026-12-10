"use client";

import { useEffect, useState } from "react";

import styles from "./page.module.css";

export type NavItem = { id: string; label: string } | { group: string };

/** The page's contents; the section being read is marked as current. */
export function DesignNav({ items, label }: { items: NavItem[]; label: string }) {
  const [current, setCurrent] = useState<string | null>(null);

  // The current section is the last one whose top has passed a line near the top of the window.
  useEffect(() => {
    const ids = items.flatMap((i) => ("id" in i ? [i.id] : []));
    function update() {
      let at: string | null = ids[0] ?? null;
      for (const id of ids) {
        const el = document.getElementById(id);
        if (el && el.getBoundingClientRect().top < 120) at = id;
      }
      setCurrent(at);
    }
    update();
    window.addEventListener("scroll", update, { passive: true });
    return () => window.removeEventListener("scroll", update);
  }, [items]);

  return (
    <nav className={styles.nav} aria-label={label}>
      {items.map((item) =>
        "group" in item ? (
          <b key={item.group}>{item.group}</b>
        ) : (
          <a key={item.id} href={`#${item.id}`} aria-current={current === item.id ? "location" : undefined}>
            {item.label}
          </a>
        ),
      )}
    </nav>
  );
}
