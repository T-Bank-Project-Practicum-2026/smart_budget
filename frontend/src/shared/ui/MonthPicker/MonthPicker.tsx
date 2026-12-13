import { useEffect, useRef, useState } from "react";
import chevron from "../ExpensesHeader/chevron-down.svg";
import styles from "./MonthPicker.module.scss";

type MonthPickerProps = { value: string; onChange: (value: string) => void };

function lastMonths(count = 12) {
  const now = new Date();
  return Array.from({ length: count }, (_, i) => {
    const d = new Date(now.getFullYear(), now.getMonth() - i, 1);
    const value = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
    const label = d.toLocaleDateString("ru-RU", {
      month: "long",
      year: "numeric",
    });
    return { value, label };
  });
}

export function MonthPicker({ value, onChange }: MonthPickerProps) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  const months = lastMonths();

  useEffect(() => {
    if (!open) return;
    const close = (e: MouseEvent) => {
      if (!ref.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", close);
    return () => document.removeEventListener("mousedown", close);
  }, [open]);

  return (
    <div className={styles.root} ref={ref}>
      <button
        type="button"
        className={styles.button}
        aria-label="Выбрать месяц"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        <img
          src={chevron}
          alt=""
          style={{ transform: open ? "rotate(180deg)" : undefined }}
        />
      </button>
      {open && (
        <ul className={styles.menu}>
          {months.map((m) => (
            <li key={m.value}>
              <button
                type="button"
                data-active={m.value === value}
                onClick={() => {
                  onChange(m.value);
                  setOpen(false);
                }}
              >
                {m.label}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
