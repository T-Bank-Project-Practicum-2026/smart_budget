import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import styles from "./DateSelector.module.scss";

interface DateSelectorProps {
  value?: string;
  onChange?: (date: string) => void;
  label?: string;
  min?: string;
  max?: string;
}

const MONTHS = [
  "Январь",
  "Февраль",
  "Март",
  "Апрель",
  "Май",
  "Июнь",
  "Июль",
  "Август",
  "Сентябрь",
  "Октябрь",
  "Ноябрь",
  "Декабрь",
];

const WEEKDAYS = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];

function toISO(date: Date): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;
}

function parseISO(value: string): Date {
  const [y, m, d] = value.split("-").map(Number);
  return new Date(y, (m ?? 1) - 1, d ?? 1);
}

function formatDisplay(value: string): string {
  if (!value) return "";
  const [y, m, d] = value.split("-");
  return `${d}.${m}.${y}`;
}

function DateSelector({ value, onChange, label, min, max }: DateSelectorProps) {
  const [date, setDate] = useState<string>(value ?? toISO(new Date()));
  const [open, setOpen] = useState(false);
  const [viewDate, setViewDate] = useState<Date>(() => parseISO(date));
  const [coords, setCoords] = useState<{ top: number; left: number } | null>(
    null,
  );

  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const popoverRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (value) {
      setDate(value);
      setViewDate(parseISO(value));
    }
  }, [value]);

  const updatePosition = () => {
    if (!triggerRef.current) return;
    const rect = triggerRef.current.getBoundingClientRect();
    const popoverHeight = popoverRef.current?.offsetHeight ?? 320;
    const popoverWidth = popoverRef.current?.offsetWidth ?? 280;

    let top = rect.bottom + 6;
    let left = rect.left;

    const spaceBelow = window.innerHeight - rect.bottom;
    if (spaceBelow < popoverHeight + 6 && rect.top > popoverHeight + 6) {
      top = rect.top - popoverHeight - 6;
    }

    if (left + popoverWidth > window.innerWidth - 8) {
      left = window.innerWidth - popoverWidth - 8;
    }
    if (left < 8) left = 8;

    setCoords({ top, left });
  };

  useLayoutEffect(() => {
    if (!open) return;
    updatePosition();

    const handle = () => updatePosition();
    window.addEventListener("resize", handle);
    window.addEventListener("scroll", handle, true);
    return () => {
      window.removeEventListener("resize", handle);
      window.removeEventListener("scroll", handle, true);
    };
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const handleClickOutside = (e: MouseEvent) => {
      const target = e.target as Node;
      if (
        rootRef.current?.contains(target) ||
        popoverRef.current?.contains(target)
      ) {
        return;
      }
      setOpen(false);
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("keydown", handleKey);
    return () => document.removeEventListener("keydown", handleKey);
  }, [open]);

  const minDate = min ? parseISO(min) : null;
  const maxDate = max ? parseISO(max) : null;

  const isDisabled = (d: Date) => {
    if (minDate && d < minDate) return true;
    if (maxDate && d > maxDate) return true;
    return false;
  };

  const handleSelect = (d: Date) => {
    if (isDisabled(d)) return;
    const iso = toISO(d);
    setDate(iso);
    onChange?.(iso);
    setOpen(false);
  };

  const changeMonth = (delta: number) => {
    setViewDate(
      (prev) => new Date(prev.getFullYear(), prev.getMonth() + delta, 1),
    );
  };

  const year = viewDate.getFullYear();
  const month = viewDate.getMonth();

  const firstDay = new Date(year, month, 1);
  const startOffset = (firstDay.getDay() + 6) % 7;
  const daysInMonth = new Date(year, month + 1, 0).getDate();

  const cells: (Date | null)[] = [];
  for (let i = 0; i < startOffset; i++) cells.push(null);
  for (let d = 1; d <= daysInMonth; d++) cells.push(new Date(year, month, d));

  const selectedISO = date;
  const todayISO = toISO(new Date());

  const popover =
    open && coords
      ? createPortal(
          <div
            ref={popoverRef}
            className={styles.popover}
            role="dialog"
            style={{ position: "fixed", top: coords.top, left: coords.left }}
          >
            <div className={styles.header}>
              <button
                type="button"
                className={styles.navBtn}
                onClick={() => changeMonth(-1)}
                aria-label="Предыдущий месяц"
              >
                ‹
              </button>
              <div className={styles.monthLabel}>
                {MONTHS[month]} {year}
              </div>
              <button
                type="button"
                className={styles.navBtn}
                onClick={() => changeMonth(1)}
                aria-label="Следующий месяц"
              >
                ›
              </button>
            </div>

            <div className={styles.weekdays}>
              {WEEKDAYS.map((w) => (
                <div
                  style={{
                    color: w === "Вс" || w === "Сб" ? "#D63232" : "#777777",
                  }}
                  key={w}
                  className={styles.weekday}
                >
                  {w}
                </div>
              ))}
            </div>

            <div className={styles.days}>
              {cells.map((cell, i) => {
                if (!cell) {
                  return (
                    <div key={`empty-${i}`} className={styles.emptyCell} />
                  );
                }
                const iso = toISO(cell);
                const disabled = isDisabled(cell);
                const isSelected = iso === selectedISO;
                const isToday = iso === todayISO;

                return (
                  <button
                    key={iso}
                    type="button"
                    className={[
                      styles.day,
                      isSelected ? styles.daySelected : "",
                      isToday ? styles.dayToday : "",
                    ]
                      .filter(Boolean)
                      .join(" ")}
                    disabled={disabled}
                    onClick={() => handleSelect(cell)}
                  >
                    {cell.getDate()}
                  </button>
                );
              })}
            </div>
          </div>,
          document.body,
        )
      : null;

  return (
    <div className={styles.container} ref={rootRef}>
      <button
        ref={triggerRef}
        type="button"
        className={styles.trigger}
        onClick={() => setOpen((o) => !o)}
        aria-label={label}
        aria-haspopup="dialog"
        aria-expanded={open}
      >
        <span className={styles.value}>
          {formatDisplay(date) || "Выберите дату"}
        </span>
      </button>

      {popover}
    </div>
  );
}

export default DateSelector;
