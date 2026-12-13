import React, { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Modal } from "@/shared/ui/Modal/Modal";
import Button from "@/shared/ui/Button";
import { CategoryBadge } from "@/entities/category";
import {
  CATEGORIES,
  getCategoryIconUrl,
} from "@/features/operations/config/categories";
import {
  Budget,
  getBudget,
  saveBudget,
} from "@/shared/api/endpoints/getBudget";
import { QueryKeys } from "@/shared/api/queryKeys";
import SaveIcon from "@shared/ui/logo/save.svg";
import TrashIcon from "@shared/ui/logo/trash.svg";
import styles from "./BudgetPlanModal.module.scss";
import { CategoryPickerItem } from "@/features/operations/ui/CategoryPickerItem/CategoryPickerItem";
import InputWithCurrency from "@/shared/ui/input_with_currency/InputWithCurrency";
import Input from "@/shared/ui/input/Input";

type Props = { month: string; onClose: () => void };

const toRubles = (kopecks: string) => String(Number(kopecks) / 100);
const toKopecks = (rubles: string) =>
  String(Math.round(Number(rubles || "0") * 100));
const clean = (value: string) =>
  value.replace(",", ".").match(/^\d*(\.\d{0,2})?/)?.[0] ?? "";

export function BudgetPlanModal({ month, onClose }: Props) {
  const budget = useQuery({
    queryKey: [QueryKeys.expenses, "budget", month],
    queryFn: () => getBudget(month),
    refetchOnMount: "always",
  });

  return (
    <Modal isOpen onClose={onClose} title="Управление планом">
      {budget.isError ? (
        <p>Не удалось загрузить бюджет</p>
      ) : budget.data && budget.isFetchedAfterMount ? (
        <PlanForm month={month} budget={budget.data} onClose={onClose} />
      ) : (
        <p>Загрузка…</p>
      )}
    </Modal>
  );
}

function PlanForm({ month, budget, onClose }: Props & { budget: Budget }) {
  const queryClient = useQueryClient();
  const [search, setSearch] = useState("");
  const [income, setIncome] = useState(() =>
    budget.plan ? toRubles(budget.plan.plannedIncomeKopecks) : "",
  );
  const [limits, setLimits] = useState<Record<string, string>>(() =>
    Object.fromEntries(
      (budget.plan?.limits ?? []).map((l) => [
        l.categoryId,
        toRubles(l.limitKopecks),
      ]),
    ),
  );

  const [activeId, setActiveId] = useState<string | null>(null);
  const active = CATEGORIES.find((c) => c.id === activeId) ?? null;

  const save = useMutation({
    mutationFn: () =>
      saveBudget(month, {
        mode: "fixed",
        plannedIncomeKopecks: toKopecks(income),
        limits: Object.entries(limits)
          .filter(([, value]) => value !== "")
          .map(([categoryId, value]) => ({
            categoryId,
            limitKopecks: toKopecks(value),
          })),
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: [QueryKeys.expenses] });
      onClose();
    },
  });

  const query = search.trim().toLowerCase();

  return (
    <div className={styles.form}>
      <label className={styles.row}>
        <span>Ежемесячный доход</span>
        <InputWithCurrency
          placeholder="Не указан"
          value={income}
          onChange={(e) => setIncome(clean(e.target.value))}
        />
      </label>
      <Input
        placeholder="Поиск по категориям"
        value={search}
        onChange={(e) => setSearch(e.target.value)}
      />
      {active && (
        <label className={styles.row}>
          <div className={styles.category_title}>
            <span>План на месяц:</span>
            <CategoryBadge
              title={active.name}
              color={active.color}
              image={getCategoryIconUrl(active.id)}
            />
          </div>
          <InputWithCurrency
            placeholder="План не установлен"
            value={limits[active.id] ?? ""}
            onChange={(e) =>
              setLimits({ ...limits, [active.id]: clean(e.target.value) })
            }
          />
        </label>
      )}
      <div className={styles.list}>
        {CATEGORIES.filter((c) => c.name.toLowerCase().includes(query))
          .sort(
            (a, b) => (Number(limits[b.id]) || 0) - (Number(limits[a.id]) || 0),
          )
          .map((c) => (
            <CategoryPickerItem
              key={c.id}
              category={c}
              selected={activeId === c.id}
              dimmed={activeId !== null && activeId !== c.id}
              value={Number(limits[c.id]) || undefined}
              onClick={(picked) =>
                setActiveId((prev) => (prev === picked.id ? null : picked.id))
              }
            />
          ))}
      </div>
      {save.isError && (
        <p className={styles.error}>Не удалось сохранить план</p>
      )}
      <div className={styles.actions}>
        <Button
          isDisabled={save.isPending}
          onClick={() => setLimits({})}
          image={TrashIcon}
        />
        <Button
          isDisabled={save.isPending}
          onClick={() => save.mutate()}
          image={SaveIcon}
        >
          Сохранить
        </Button>
      </div>
    </div>
  );
}
