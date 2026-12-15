import React, { useEffect, useRef, useState } from "react";
import styles from "./SortSelect.module.scss";

import AscIcon from "@shared/ui/logo/list-sort-ascending.svg";
import DescIcon from "@shared/ui/logo/list-sort-descending.svg";

export type SortOrder =
  | "expenses_desc"
  | "expenses_asc"
  | "income_desc"
  | "income_asc"
  | "plan_desc"
  | "plan_asc"
  | "balance_desc"
  | "balance_asc";

interface SortOption {
  value: SortOrder;
  label: string;
  icon: string;
}

const OPTIONS: SortOption[] = [
  { value: "income_desc", label: "Доходы", icon: DescIcon },
  { value: "income_asc", label: "Доходы", icon: AscIcon },
  { value: "expenses_desc", label: "Расходы", icon: DescIcon },
  { value: "expenses_asc", label: "Расходы", icon: AscIcon },
  { value: "plan_desc", label: "План", icon: DescIcon },
  { value: "plan_asc", label: "План", icon: AscIcon },
  { value: "balance_desc", label: "Остаток", icon: DescIcon },
  { value: "balance_asc", label: "Остаток", icon: AscIcon },
];

interface SortSelectProps {
  value: SortOrder;
  onChange: (value: SortOrder) => void;
}

export function SortSelect({ value, onChange }: SortSelectProps) {
  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(0);
  const rootRef = useRef<HTMLDivElement>(null);
  const listRef = useRef<HTMLUListElement>(null);

  const selected = OPTIONS.find((o) => o.value === value) ?? OPTIONS[0];

  useEffect(() => {
    if (!open) return;
    const handleClickOutside = (e: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, [open]);

  useEffect(() => {
    if (open) {
      const el = listRef.current?.children[activeIndex] as
        | HTMLElement
        | undefined;
      el?.focus();
    }
  }, [open, activeIndex]);

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (!open) {
      if (e.key === "Enter" || e.key === " " || e.key === "ArrowDown") {
        e.preventDefault();
        setOpen(true);
        setActiveIndex(OPTIONS.findIndex((o) => o.value === value));
      }
      return;
    }

    switch (e.key) {
      case "ArrowDown":
        e.preventDefault();
        setActiveIndex((i) => (i + 1) % OPTIONS.length);
        break;
      case "ArrowUp":
        e.preventDefault();
        setActiveIndex((i) => (i - 1 + OPTIONS.length) % OPTIONS.length);
        break;
      case "Enter":
      case " ":
        e.preventDefault();
        onChange(OPTIONS[activeIndex].value);
        setOpen(false);
        break;
      case "Escape":
        e.preventDefault();
        setOpen(false);
        break;
      case "Tab":
        setOpen(false);
        break;
    }
  };

  return (
    <div className={styles.root} ref={rootRef}>
      <button
        type="button"
        className={styles.trigger}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label="Сортировка по расходам"
        onClick={() => setOpen((v) => !v)}
        onKeyDown={handleKeyDown}
      >
        <img
          src={selected.icon}
          alt=""
          aria-hidden="true"
          className={styles.icon}
        />
        <span>{selected.label}</span>
        <svg
          className={`${styles.chevron} ${open ? styles.chevronOpen : ""}`}
          width="12"
          height="12"
          viewBox="0 0 12 12"
          aria-hidden="true"
        >
          <path
            d="M2 4l4 4 4-4"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
          />
        </svg>
      </button>

      {open && (
        <ul
          className={styles.list}
          role="listbox"
          ref={listRef}
          aria-label="Сортировка по расходам"
          tabIndex={-1}
        >
          {OPTIONS.map((option, index) => {
            const isSelected = option.value === value;
            const isActive = index === activeIndex;
            return (
              <li
                key={option.value}
                role="option"
                aria-selected={isSelected}
                tabIndex={-1}
                className={`${styles.item} ${isActive ? styles.itemActive : ""} ${
                  isSelected ? styles.itemSelected : ""
                }`}
                onClick={() => {
                  onChange(option.value);
                  setOpen(false);
                }}
                onMouseEnter={() => setActiveIndex(index)}
                onKeyDown={handleKeyDown}
              >
                <img
                  src={option.icon}
                  alt=""
                  aria-hidden="true"
                  className={styles.icon}
                />
                <span>{option.label}</span>
                {isSelected && (
                  <svg
                    className={styles.check}
                    width="14"
                    height="14"
                    viewBox="0 0 14 14"
                    aria-hidden="true"
                  >
                    <path
                      d="M2 7l3.5 3.5L12 4"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="1.8"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                    />
                  </svg>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
