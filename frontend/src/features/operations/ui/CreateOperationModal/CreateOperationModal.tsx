import React, { useEffect, useMemo, useState } from "react";
import { Modal } from "@/shared/ui/Modal/Modal";
import Button from "@/shared/ui/Button";
import { CategoryPickerItem } from "../CategoryPickerItem/CategoryPickerItem";
import { CategoryBadge } from "@/entities/category";
import Input from "@/shared/ui/input/Input";
import InputWithCurrency from "@/shared/ui/input_with_currency/InputWithCurrency";
import { getCategoryIconUrl } from "../../config/categories";

import SaveIcon from "@shared/ui/logo/save.svg";
import TrashIcon from "@shared/ui/logo/trash.svg";

import { CATEGORIES, type Category } from "../../config/categories";
import { useCreateOperation } from "../../api/useCreateOperation";
import { uuid } from "@/shared/lib/uuid";
import styles from "./CreateOperationModal.module.scss";

interface CreateOperationModalProps {
  isOpen: boolean;
  onClose: () => void;
}

type OperationType = "income" | "expense";

const todayIsoDate = () => new Date().toISOString().slice(0, 10);

const parseAmountToKopecks = (formatted: string): number => {
  const rubles = Number(formatted.replace(/\D/g, "") || "0");
  return rubles * 100;
};

export default function CreateOperationModal({
  isOpen,
  onClose,
}: CreateOperationModalProps) {
  const [type, setType] = useState<OperationType>("expense");
  const [amount, setAmount] = useState("");
  const [category, setCategory] = useState<Category | null>(null);
  const [search, setSearch] = useState("");
  const [merchant, setMerchant] = useState("");
  const [mcc, setMcc] = useState("");
  const [date, setDate] = useState(todayIsoDate);
  const [idempotencyKey, setIdempotencyKey] = useState("");

  const { mutate, isPending, error } = useCreateOperation();

  useEffect(() => {
    if (isOpen) setIdempotencyKey(uuid());
  }, [isOpen]);

  const filteredCategories = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return CATEGORIES;
    return CATEGORIES.filter((c) => c.name.toLowerCase().includes(q));
  }, [search]);

  const reset = () => {
    setType("expense");
    setAmount("");
    setCategory(null);
    setSearch("");
    setMerchant("");
    setMcc("");
    setDate(todayIsoDate());
    setIdempotencyKey(uuid());
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!amount || !category) return;

    const kopecks = parseAmountToKopecks(amount);
    const signedKopecks = type === "income" ? kopecks : -kopecks;

    mutate(
      {
        dto: {
          amount: String(signedKopecks),
          categoryId: category.id,
          ignored: false,
          mcc: mcc.trim(),
          merchant: merchant.trim(),
          occurredAt: new Date(date).toISOString(),
        },
        idempotencyKey,
      },
      {
        onSuccess: () => {
          reset();
          onClose();
        },
      },
    );
  };

  const handleClose = () => {
    reset();
    onClose();
  };

  const handlePickCategory = (picked: Category) => {
    setCategory((prev) => (prev?.id === picked.id ? null : picked));
  };

  return (
    <Modal isOpen={isOpen} onClose={handleClose} title="Добавление операции">
      <form className={styles.content} onSubmit={handleSubmit}>
        <div className={styles.field}>
          <span className={styles.label}>Тип операции</span>
          <div className={styles.segmented}>
            <button
              type="button"
              className={`${styles.segment} ${type === "income" ? styles.segmentActive : ""}`}
              onClick={() => setType("income")}
            >
              Доход
            </button>
            <button
              type="button"
              className={`${styles.segment} ${type === "expense" ? styles.segmentActive : ""}`}
              onClick={() => setType("expense")}
            >
              Расход
            </button>
          </div>
        </div>

        <div className={styles.field}>
          <span className={styles.label}>Сумма</span>
          <InputWithCurrency
            placeholder="0"
            value={amount}
            onChange={(e) =>
              setAmount(e.target.value.replace(/\D/g, "").replace(/^0+/, ""))
            }
          />
        </div>

        {/* Категория */}
        <div className={styles.field}>
          <span className={styles.label}>Категория</span>

          {category && (
            <div className={styles.selectedCategory}>
              <CategoryBadge
                color={category.color}
                title={category.name}
                image={getCategoryIconUrl(category.id)}
              />
            </div>
          )}

          <Input
            placeholder="Поиск по категориям"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <div
            className={styles.categoryList}
            style={{ "--visible": 4 } as React.CSSProperties}
          >
            {filteredCategories.length > 0 ? (
              filteredCategories.map((c) => {
                const isSelected = category?.id === c.id;
                return (
                  <CategoryPickerItem
                    key={c.id}
                    category={c}
                    selected={isSelected}
                    dimmed={category !== null && !isSelected}
                    onClick={handlePickCategory}
                  />
                );
              })
            ) : (
              <span className={styles.empty}>Ничего не найдено</span>
            )}
          </div>
        </div>

        <label className={styles.field}>
          <span className={styles.label}>Мерчант</span>
          <Input
            placeholder="Название магазина / сервиса"
            value={merchant}
            onChange={(e) => setMerchant(e.target.value)}
          />
        </label>

        <label className={styles.field}>
          <span className={styles.label}>MCC</span>
          <Input
            placeholder="Например, 5411"
            value={mcc}
            onChange={(e) =>
              setMcc(e.target.value.replace(/\D/g, "").slice(0, 4))
            }
          />
        </label>

        {/* Дата */}
        <label className={styles.field}>
          <span className={styles.label}>Дата операции</span>
          <Input
            type="date"
            value={date}
            onChange={(e) => setDate(e.target.value)}
          />
        </label>

        {error && (
          <span className={styles.error}>
            Не удалось добавить операцию: {error.message}
          </span>
        )}

        <div className={styles.actions}>
          <Button isDisabled={isPending} onClick={reset} image={TrashIcon} />
          <Button
            type="submit"
            isDisabled={!amount || !category || isPending}
            image={SaveIcon}
          >
            Сохранить
          </Button>
        </div>
      </form>
    </Modal>
  );
}
