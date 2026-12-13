import styles from "./GoalSkeleton.module.scss";

export function GoalSkeleton({ view }: { view: "card" | "row" }) {
  return <div className={view === "card" ? styles.card : styles.row} />;
}
