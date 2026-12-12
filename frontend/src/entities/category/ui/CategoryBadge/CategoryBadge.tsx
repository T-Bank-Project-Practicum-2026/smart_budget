import React from "react";
import styles from "./CategoryBadge.module.scss";
import { formatCurrency } from "../../../../shared/lib/format-currency";

export interface CategoryBadgeProps {
  image?: string;
  categoryId?: string | null;
  color: string;
  title?: string;
  value?: number;
  className?: string;
  style?: React.CSSProperties;
}

export function CategoryBadge({
  image,
                                categoryId,
  color,
  title,
  value,
  className,
  style,
}: CategoryBadgeProps) {
  const iconSrc =
      image ?? (categoryId ? `/icons/${categoryId}.svg` : "/icons/uncategorized.svg");

  return (
    <div
      style={{
        backgroundColor: `${color}50`,
        border: `1px solid ${color}75`,
        ...style,
      }}
      className={`${styles.container} ${className ?? ""}`}
    >
      <div style={{ backgroundColor: color }} className={styles.icon_container}>
        <img
            className={styles.icon}
            src={iconSrc}
            alt={title ?? categoryId ?? "category"}
            onError={(e) => {
              if (!e.currentTarget.src.endsWith("/icons/uncategorized.svg")) {
                e.currentTarget.src = "/icons/uncategorized.svg";
              }
            }}
        />
      </div>
      {title ? <a className={styles.title}>{title}</a> : ""}
      {value ? <a className={styles.value}>{formatCurrency(value)}</a> : ""}
    </div>
  );
}
