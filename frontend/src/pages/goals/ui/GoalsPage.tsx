import { Dispatch, SetStateAction, useState } from "react";
import { GoalCard, GoalRow } from "@/shared/ui/goal";
import styles from "./GoalsPage.module.scss";
import Button from "@/shared/ui/Button";
import Plus from "@shared/ui/logo/plus.svg";

import GoalCar from "@shared/ui/logo/goal_car.png";
import { CreateGoalModal } from "@/features/create-goal";
import RowsIcon from "@shared/ui/logo/rows-3.svg";
import GridIcon from "@shared/ui/logo/layout-grid.svg";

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
  const [data, setData] = useState([
    {
      id: 1,
      image: GoalCar,
      title: "Машина",
      accumulated: 0,
      total: 150000,
      deadline: 1825785465,
      monthly: 10000,
      isExample: true,
      percent: 0,
    },
    {
      id: 2,
      image: GoalCar,
      title: "Квартира",
      accumulated: 0,
      total: 1500000,
      deadline: 1825785465,
      monthly: 10000,
      isExample: true,
      percent: 0,
    },
    {
      id: 3,
      image: GoalCar,
      title: "Ноутбук",
      accumulated: 0,
      total: 1500000,
      deadline: 1825785465,
      monthly: 10000,
      isExample: true,
      percent: 0,
    },
  ]);
  const [view, setView] = useState<View>("row");

  const goalsClass =
    view === "card" ? styles.goals_container : styles.goals_list;

  const renderGoal = (goal: (typeof data)[number], isExample: boolean) =>
    view === "card" ? (
      <GoalCard
        key={goal.id}
        image={goal.image}
        title={goal.title}
        accumulated={goal.accumulated}
        total={goal.total}
        deadline={goal.deadline}
        monthly={goal.monthly}
        isExample={isExample}
        percent={goal.percent}
      />
    ) : (
      <GoalRow
        key={goal.id}
        image={goal.image}
        title={goal.title}
        accumulated={goal.accumulated}
        total={goal.total}
        deadline={goal.deadline}
        monthly={goal.monthly}
        isExample={isExample}
        percent={goal.percent}
      />
    );

  return (
    <div className={styles.page}>
      <section className={styles.title}>
        <h1>Мои цели</h1>
        <div className={styles.buttons}>
          <ViewSelector view={view} setView={setView} />
          <Button image={Plus} onClick={() => setIsOpenModal(true)} />
        </div>
      </section>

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
      )}

      <CreateGoalModal
        isOpen={isOpenModal}
        onClose={() => setIsOpenModal(false)}
      />
    </div>
  );
}
