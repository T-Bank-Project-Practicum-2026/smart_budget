import React, { useEffect, useRef, useState } from "react";
import styles from "./RadialChart.module.scss";
import { formatCurrency } from "../../../shared/lib/format-currency";
import { RadialChartSkeleton } from "./RadialChartSkeleton";
import { useBudget } from "../api/useBudget";
import {
  getCategory,
  getCategoryIconUrl,
} from "@/features/operations/config/categories";
import { CategoryBadge } from "@/entities/category";

import AscIcon from "@shared/ui/logo/list-sort-ascending.svg";
import DescIcon from "@shared/ui/logo/list-sort-descending.svg";
import { SortOrder, SortSelect } from "@/shared/ui/sort-select/ui/SortSelect";

export type Segment = {
  label: string;
  value: number;
  plan: string | null;
  remaining: string | null;
  color: string;
  dash: number;
  gap: number;
  startAngle: number;
};

interface ChartSegment {
  label: string;
  value: number;
  plan: string | null;
  color: string;
}

interface RadialChartProps {
  size?: number;
  thickness?: number;
  month: string;
}

const money = (kopecks: string | null) =>
  kopecks == null ? "-" : formatCurrency(Number(kopecks) / 100);

export function RadialChart({
  size = 240,
  thickness = 32,
  month,
}: RadialChartProps) {
  const budget = useBudget(month);
  const [order, setOrder] = useState<SortOrder>("expenses_desc");
  const [selectedSegment, setSelectedSegment] = useState<Segment | null>(null);
  const scrollRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const box = scrollRef.current;
    if (!box || !selectedSegment) return;
    const row = box.querySelector<HTMLElement>(
      `[data-cat="${selectedSegment.label}"]`,
    );
    const head = box.querySelector("thead")?.clientHeight ?? 0;
    if (row) box.scrollTo({ top: row.offsetTop - head, behavior: "smooth" });
  }, [selectedSegment]);

  if (budget.isPending || budget.isError) {
    return (
      <div className={styles.container}>
        <RadialChartSkeleton />
      </div>
    );
  }

  const { actualKopecks: totalRaw } = budget.data;

  const items = [...(budget.data.items ?? [])].sort((a, b) => {
    let aVal: number;
    let bVal: number;

    switch (order) {
      case "expenses_asc":
        aVal = Number(a.actualKopecks) || 0;
        bVal = Number(b.actualKopecks) || 0;
        return aVal - bVal;
      case "expenses_desc":
        aVal = Number(a.actualKopecks) || 0;
        bVal = Number(b.actualKopecks) || 0;
        return bVal - aVal;
      case "plan_asc":
        aVal = Number(a.limitKopecks) || 0;
        bVal = Number(b.limitKopecks) || 0;
        return aVal - bVal;
      case "plan_desc":
        aVal = Number(a.limitKopecks) || 0;
        bVal = Number(b.limitKopecks) || 0;
        return bVal - aVal;
      case "balance_asc":
        aVal = Number(a.remainingKopecks) || 0;
        bVal = Number(b.remainingKopecks) || 0;
        return aVal - bVal;
      case "balance_desc":
        aVal = Number(a.remainingKopecks) || 0;
        bVal = Number(b.remainingKopecks) || 0;
        return bVal - aVal;
      default:
        return 0;
    }
  });

  const total = Number(totalRaw) || 0;

  if (items.length === 0) {
    return (
      <div className={styles.container}>
        <p className={styles.empty}>Нет расходов за этот месяц</p>
      </div>
    );
  }

  const radius = (size - thickness) / 2;
  const center = size / 2;
  const circumference = 2 * Math.PI * radius;
  const gapPx = 2;

  let running = 0;

  const segments = items.map((item, index) => {
    const value = Number(item.actualKopecks) || 0;
    const fraction = total > 0 ? value / total : 0;
    const dash = Math.max(0, fraction * circumference - gapPx);
    const gap = circumference - dash;
    const startAngle = (total > 0 ? running / total : 0) * 360 - 90;
    running += value;

    return {
      label: item.categoryId,
      value,
      plan: item.limitKopecks,
      remaining: item.remainingKopecks,
      color: getCategory(item.categoryId).color,
      dash,
      gap,
      startAngle,
    };
  });

  const renderOrder = [...segments].reverse();

  return (
    <div className={styles.layout}>
      <div className={styles.wrapper}>
        <div className={styles.header}>
          <h2>Дашборд</h2>
          <SortSelect value={order} onChange={setOrder} />
        </div>
        <div className={styles.body}>
          <div className={styles.chart} style={{ width: size, height: size }}>
            <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`}>
              <circle
                className={styles.track}
                cx={center}
                cy={center}
                r={radius}
                strokeWidth={thickness}
              />
              {renderOrder.map((segment) => {
                const originalIndex = segments.indexOf(segment);
                return (
                  <circle
                    key={originalIndex}
                    className={styles.segment}
                    cx={center}
                    cy={center}
                    r={radius}
                    strokeWidth={thickness}
                    strokeDasharray={`${segment.dash} ${segment.gap}`}
                    strokeDashoffset={0}
                    transform={`rotate(${segment.startAngle} ${center} ${center})`}
                    style={{
                      opacity:
                        selectedSegment &&
                        selectedSegment.label !== segment.label
                          ? 0.5
                          : 1,
                      stroke: getCategory(segment.label).color,
                      fill: "none",
                      animationDelay: `${originalIndex * 0.15}s`,
                    }}
                    onMouseEnter={() => setSelectedSegment(segment)}
                    onMouseLeave={() => setSelectedSegment(null)}
                  />
                );
              })}
            </svg>
            <div className={styles.center}>
              <span className={styles.total}>
                {selectedSegment === null ? (
                  formatCurrency(total / 100)
                ) : (
                  <div className={styles.total_category}>
                    <span>{formatCurrency(selectedSegment.value / 100)}</span>
                    <span
                      style={{
                        color: getCategory(selectedSegment.label).color,
                      }}
                      className={styles.category_name}
                    >
                      {getCategory(selectedSegment.label).name}
                    </span>
                  </div>
                )}
              </span>
            </div>
          </div>

          <div className={styles.scroll} ref={scrollRef}>
            <table className={styles.table}>
              <thead>
                <tr>
                  <th className={styles.thCategory}>Категории</th>
                  <th className={styles.thValue}>Расходы</th>
                  <th className={`${styles.thValue} ${styles.hideSmall}`}>
                    План
                  </th>
                  <th className={styles.thValue}>Остаток</th>
                </tr>
              </thead>
              <tbody>
                {segments.map((segment, index) => (
                  <tr
                    key={index}
                    data-cat={segment.label}
                    className={
                      segment.label === selectedSegment?.label
                        ? styles.selected_row
                        : styles.row
                    }
                    style={{
                      backgroundColor:
                        segment.label === selectedSegment?.label
                          ? `${getCategory(segment.label).color}25`
                          : "transparent",
                      borderRadius: "12px",
                    }}
                    onMouseEnter={() => setSelectedSegment(segment)}
                    onMouseLeave={() => setSelectedSegment(null)}
                  >
                    <td className={styles.tdCategory}>
                      <CategoryBadge
                        color={getCategory(segment.label).color}
                        image={getCategoryIconUrl(segment.label)}
                      />
                      <span className={styles.label}>
                        {getCategory(segment.label).name}
                      </span>
                    </td>
                    <td className={styles.tdValue}>
                      {formatCurrency(segment.value / 100)}
                    </td>
                    <td className={`${styles.tdValue} ${styles.hideSmall}`}>
                      {money(segment.plan)}
                    </td>
                    <td
                      className={styles.tdValue}
                      data-over={Number(segment.remaining) < 0}
                    >
                      {money(segment.remaining)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  );
}
