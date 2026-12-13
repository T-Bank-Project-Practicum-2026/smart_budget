import { CategoryBadge } from "@/entities/category";
import { getCategoryIconUrl, type Category } from "../../config/categories";
import styles from "./CategoryPickerItem.module.scss";

interface CategoryPickerItemProps {
  category: Category;
  selected: boolean;
  dimmed: boolean;
  onClick: (category: Category) => void;
  value?: number;
}

export function CategoryPickerItem({
  category,
  selected,
  dimmed,
  onClick,
  value,
}: CategoryPickerItemProps) {
  return (
    <button
      type="button"
      className={[
        styles.item,
        selected ? styles.selected : "",
        dimmed ? styles.dimmed : "",
      ]
        .filter(Boolean)
        .join(" ")}
      onClick={() => onClick(category)}
      aria-pressed={selected}
    >
      <CategoryBadge
        color={category.color}
        title={category.name}
        value={value}
        image={getCategoryIconUrl(category.id)}
      />
    </button>
  );
}
