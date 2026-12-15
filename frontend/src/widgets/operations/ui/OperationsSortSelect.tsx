import React, { useEffect, useRef, useState } from "react";
import styles from "@/shared/ui/sort-select/ui/SortSelect.module.scss";
import AscIcon from "@shared/ui/logo/list-sort-ascending.svg";
import DescIcon from "@shared/ui/logo/list-sort-descending.svg";

export type OperationsSortValue =
  | "date_asc"
  | "date_desc"
  | "amount_desc"
  | "amount_asc";

interface Option {
  value: OperationsSortValue;
  label: string;
  icon: string;
}

const OPTIONS: Option[] = [
  { value: "date_asc", label: "По дате (старые)", icon: DescIcon },
  { value: "date_desc", label: "По дате (новые)", icon: AscIcon },
  { value: "amount_desc", label: "По сумме", icon: DescIcon },
  { value: "amount_asc", label: "По сумме", icon: AscIcon },
];

export function OperationsSortSelect({
  value,
  onChange,
}: {
  value: OperationsSortValue;
  onChange: (value: OperationsSortValue) => void;
}) {
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);

  const selected = OPTIONS.find((o) => o.value === value) ?? OPTIONS[1];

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

  return (
    <div className={styles.root} ref={rootRef}>
      <button
        type="button"
        className={styles.trigger}
        aria-haspopup="listbox"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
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
        <ul className={styles.list} role="listbox">
          {OPTIONS.map((option) => {
            const isSelected = option.value === value;
            return (
              <li
                key={option.value}
                role="option"
                aria-selected={isSelected}
                className={`${styles.item} ${isSelected ? styles.itemSelected : ""}`}
                onClick={() => {
                  onChange(option.value);
                  setOpen(false);
                }}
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
