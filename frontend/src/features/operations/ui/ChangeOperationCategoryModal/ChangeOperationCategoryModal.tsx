import React, { useEffect, useMemo, useState } from "react";
import { Modal } from "@/shared/ui/Modal/Modal";
import Button from "@/shared/ui/Button";
import Input from "@/shared/ui/input/Input";
import { CategoryBadge } from "@/entities/category";
import { CategoryPickerItem } from "../CategoryPickerItem/CategoryPickerItem";
import {
  CATEGORIES,
  DEFAULT_CATEGORY,
  getCategoryIconUrl,
  type Category,
} from "../../config/categories";
import { useChangeOperationCategory } from "../../api/useChangeOperationCategory";
import SaveIcon from "@shared/ui/logo/save.svg";
import styles from "./ChangeOperationCategoryModal.module.scss";

export type ChangeOperationCategoryModalProps = {
  isOpen: boolean;
  onClose: () => void;
  operationId: string;
  merchant: string;
  currentCategoryId: string | null;
};

export function ChangeOperationCategoryModal({
  isOpen,
  onClose,
  operationId,
  merchant,
  currentCategoryId,
}: ChangeOperationCategoryModalProps) {
  const initialCategory = useMemo(
    () => CATEGORIES.find((c) => c.id === currentCategoryId) ?? null,
    [currentCategoryId],
  );

  const [selected, setSelected] = useState<Category | null>(initialCategory);
  const [search, setSearch] = useState("");
  const { mutate, isPending, error } = useChangeOperationCategory();

  useEffect(() => {
    if (isOpen) {
      setSelected(initialCategory);
      setSearch("");
    }
  }, [isOpen, initialCategory]);

  const filteredCategories = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return CATEGORIES;
    return CATEGORIES.filter((c) => c.name.toLowerCase().includes(q));
  }, [search]);

  const handlePickCategory = (picked: Category) => {
    setSelected((prev) => (prev?.id === picked.id ? null : picked));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const nextCategoryId = selected ? selected.id : null;

    if (nextCategoryId === currentCategoryId) {
      onClose();
      return;
    }

    mutate(
      {
        id: operationId,
        categoryId: nextCategoryId,
      },
      {
        onSuccess: () => {
          onClose();
        },
      },
    );
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Изменить категорию">
      <form className={styles.content} onSubmit={handleSubmit}>
        {merchant && (
          <div className={styles.field}>
            <span className={styles.label}>Операция</span>
            <p className={styles.merchant}>{merchant}</p>
          </div>
        )}

        <div className={styles.field}>
          <span className={styles.label}>Выбранная категория</span>
          <div className={styles.selectedCategory}>
            {selected ? (
              <CategoryBadge
                color={selected.color}
                title={selected.name}
                image={getCategoryIconUrl(selected.id)}
              />
            ) : (
              <CategoryBadge
                color={DEFAULT_CATEGORY.color}
                title={DEFAULT_CATEGORY.name}
                image={getCategoryIconUrl(null)}
              />
            )}
          </div>
        </div>

        <div className={styles.field}>
          <Input
            placeholder="Поиск по категориям"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <div
            className={styles.categoryList}
            style={{ "--visible": 5 } as React.CSSProperties}
          >
            {filteredCategories.length > 0 ? (
              filteredCategories.map((c) => {
                const isSelected = selected?.id === c.id;
                return (
                  <CategoryPickerItem
                    key={c.id}
                    category={c}
                    selected={isSelected}
                    dimmed={selected !== null && !isSelected}
                    onClick={handlePickCategory}
                  />
                );
              })
            ) : (
              <span className={styles.empty}>Ничего не найдено</span>
            )}
          </div>
        </div>

        {error && <p className={styles.error}>Не удалось изменить категорию</p>}

        <div className={styles.actions}>
          <Button type="button" onClick={onClose} isDisabled={isPending}>
            Отмена
          </Button>
          <Button type="submit" image={SaveIcon} isDisabled={isPending}>
            {isPending ? "Сохраняем..." : "Сохранить"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
