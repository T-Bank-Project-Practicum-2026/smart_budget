import { useState } from "react";
import Goal from "@shared/ui/goal";
import styles from "./GoalsPage.module.scss";
import Button from "@/shared/ui/Button";
import Plus from "@shared/ui/logo/plus.svg";

import GoalCar from "@shared/ui/logo/goal_car.png";
import GoalFlat from "@shared/ui/logo/goal_flat.png";
import { CreateGoalModal } from "@/features/create-goal";

export function GoalsPage() {
  const [isOpenModal, setIsOpenModal] = useState<boolean>(false);
  const [data, setData] = useState([]);

  return (
    <div className={styles.page}>
      <section className={styles.title}>
        <h1>Мои цели</h1>
        <div className={styles.buttons}>
          <Button image={Plus} onClick={() => setIsOpenModal(true)} />
        </div>
      </section>
      {data.length === 0 && (
        <section>
          <h2 className={styles.example_title}>
            У вас нет целей. Можно добавить из предложенных
          </h2>
          <div className={styles.goals_container}>
            <Goal
              image={GoalCar}
              title="Машина"
              accumulated={0}
              total={1500000}
              deadline={1825785465}
              monthly={10000}
              isExample={true}
              percent={0}
            />
            <Goal
              image={GoalFlat}
              title="Квартира"
              accumulated={0}
              total={100000000}
              deadline={1725785465}
              monthly={120000}
              isExample={true}
              percent={0}
            />
            <Goal
              image={GoalFlat}
              title="Ноутбук"
              accumulated={0}
              total={100000}
              deadline={1729785465}
              monthly={10000}
              isExample={true}
              percent={0}
            />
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
