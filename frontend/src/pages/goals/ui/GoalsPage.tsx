import { Dispatch, SetStateAction, useState } from "react";
import { GoalCard, GoalRow } from "@/entities/goal";
import styles from "./GoalsPage.module.scss";
import Button from "@/shared/ui/Button";
import Plus from "@shared/ui/logo/plus.svg";

import GoalCar from "@shared/ui/logo/goal_car.png";
import { CreateGoalModal } from "@/features/create-goal";
import RowsIcon from "@shared/ui/logo/rows-3.svg";
import GridIcon from "@shared/ui/logo/layout-grid.svg";
import { Goal } from "@/shared/api/endpoints/getGoals";
import { useGoals } from "@/entities/goal/api/useGoals";
import { ProgressGoalModal } from "@/features/progress-goal/ui/ProgressGoalModal";

type View = "card" | "row";

type ViewSelectorProps = {
  view: View;
  setView: Dispatch<SetStateAction<View>>;
};

function ViewSelector({ view, setView }: ViewSelectorProps) {
  return (
    <div className={styles.selector}>
      <div
        className={view === "card" ? styles.active : ""}
        onClick={() => setView("card")}
        role="button"
        aria-pressed={view === "card"}
        title="Карточки"
      >
        <img src={GridIcon} />
      </div>
      <div
        className={view === "row" ? styles.active : ""}
        onClick={() => setView("row")}
        role="button"
        aria-pressed={view === "row"}
        title="Строки"
      >
        <img src={RowsIcon} />
      </div>
    </div>
  );
}

export function GoalsPage() {
  const [isOpenModal, setIsOpenModal] = useState<boolean>(false);
  const goals = useGoals();
  const [progressGoal, setProgressGoal] = useState<Goal | null>(null);
  const [view, setView] = useState<View>("row");

  const goalsClass =
    view === "card" ? styles.goals_container : styles.goals_list;

  const renderGoal = (goal: Goal, isExample: boolean) => {
    const props = {
      key: goal.id,
      id: goal.id,
      image: GoalCar,
      title: goal.name,
      accumulated: Number((Number(goal.currentKopecks) / 100).toFixed(2)),
      total: Number((Number(goal.targetKopecks) / 100).toFixed(2)),
      deadline: Math.floor(new Date(goal.deadline).getTime() / 1000),
      monthly: Number(
        (Number(goal.recommendedMonthlyKopecks) / 100).toFixed(2),
      ),
      isExample,
      percent: Number(
        (
          Number(goal.currentKopecks) /
          100 /
          Number(goal.targetKopecks) /
          100
        ).toFixed(2),
      ),
      onProgress: (id: string) => setProgressGoal(goal),
    };

    return view === "card" ? <GoalCard {...props} /> : <GoalRow {...props} />;
  };

  return (
    <div className={styles.page}>
      <section className={styles.title}>
        <h1>Мои цели</h1>
        <div className={styles.buttons}>
          <ViewSelector view={view} setView={setView} />
          <Button image={Plus} onClick={() => setIsOpenModal(true)} />
        </div>
      </section>
      {goals.isPending && (
        <section>
          <div>Загрузка целей...</div>
        </section>
      )}

      {goals.data && (
        <section>
          <div className={goalsClass}>
            {goals.data.map((goal) => renderGoal(goal, false))}
          </div>
        </section>
      )}

      {/*       
      {data.length === 0 && (
        <section>
          <h2 className={styles.example_title}>
            У вас нет целей. Можно добавить из предложенных
          </h2>
          <div className={goalsClass}>
            {data.map((goal) => renderGoal(goal, true))}
          </div>
        </section>
      )}
      {data.length !== 0 && (
        <section>
          <div className={goalsClass}>
            {data.map((goal) => renderGoal(goal, false))}
          </div>
        </section>
      )}{" "} */}

      <CreateGoalModal
        isOpen={isOpenModal}
        onClose={() => setIsOpenModal(false)}
      />

      {progressGoal && (
        <ProgressGoalModal
          isOpen={!!progressGoal}
          onClose={() => setProgressGoal(null)}
          goalId={progressGoal.id}
          goalName={progressGoal.name}
        />
      )}
    </div>
  );
}
