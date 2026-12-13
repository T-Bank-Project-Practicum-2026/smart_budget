import { Modal } from "@/shared/ui/Modal/Modal";
import styles from "./DeleteGoalModal.module.scss";
import Button from "@/shared/ui/Button";
import TrashIcon from "../../../shared/ui/logo/trash.svg";
import { useDeleteGoal } from "../api/useDeleteGoal";

export type DeleteGoalModalProps = {
  isOpen: boolean;
  onClose: () => void;
  goalId: string;
  goalName?: string;
};

export function DeleteGoalModal({
  isOpen,
  onClose,
  goalId,
  goalName,
}: DeleteGoalModalProps) {
  const { mutate, isPending, error } = useDeleteGoal();

  const handleDelete = () => {
    mutate(goalId, {
      onSuccess: () => {
        onClose();
      },
    });
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Удалить цель">
      <div className={styles.content}>
        <p className={styles.text}>
          Вы уверены, что хотите удалить цель «{goalName ?? "—"}»? Это действие
          нельзя отменить.
        </p>

        {error && <p className={styles.error}>Не удалось удалить цель</p>}

        <div className={styles.actions}>
          <Button type="button" onClick={onClose} isDisabled={isPending}>
            Отмена
          </Button>
          <Button
            type="button"
            image={TrashIcon}
            onClick={handleDelete}
            isDisabled={isPending}
          >
            {isPending ? "Удаляем..." : "Удалить"}
          </Button>
        </div>
      </div>
    </Modal>
  );
}
