import styles from "./OperationsSkeleton.module.scss";

export function OperationsSkeleton() {
  return (
    <div className={styles.list}>
      {[0, 1, 2].map((i) => (
        <div key={i} className={styles.block} />
      ))}
    </div>
  );
}
