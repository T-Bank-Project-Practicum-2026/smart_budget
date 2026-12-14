import styles from "./ProfilePage.module.scss";
import { useMe } from "../../../features/auth/api/useMe";
import { useImports } from "../../../features/imports/api/useImports";
import { formatDate } from "../../../shared/lib/format-date";
import BankStatement from "../../../entities/bank-statement/ui/BankStatement";
import BankStatementSkeleton from "../../../entities/bank-statement/ui/BankStatementSkeleton";
import ProfileActionButtons from "../../../widgets/profile-action-buttons/ui/ProfileActionButtons";

import Mail3DIcon from "@shared/ui/logo/mail-3d.svg";
import MailIcon from "@shared/ui/logo/mail.svg";
import CalendarIcon from "@shared/ui/logo/calendar.svg";
import GlobeClockIcon from "@shared/ui/logo/globe-clock.svg";
import HashIcon from "@shared/ui/logo/hash.svg";

export function ProfilePage() {
  const me = useMe();
  const imports = useImports();

  return (
    <div className={styles.page}>
      <section className={styles.section}>
        <h1>Профиль</h1>
      </section>

      {me.isPending && <div className={styles.skeleton_container} />}
      {me.isError && (
        <span>Ошибка при загрузке профиля: {me.error.message}</span>
      )}
      {me.data && (
        <section>
          <div className={styles.container}>
            <div className={styles.info_container}>
              <div className={styles.row}>
                <div className={styles.row_title}>
                  <img src={MailIcon} alt="" />
                  <span>Почта</span>
                </div>
                <span>{me.data.email}</span>
              </div>
              <div className={styles.row}>
                <div className={styles.row_title}>
                  <img src={HashIcon} alt="" />
                  <span>ID</span>
                </div>
                <span className={styles.id}>{me.data.id}</span>
              </div>
              <div className={styles.row}>
                <div className={styles.row_title}>
                  <img src={CalendarIcon} alt="" />
                  <span>Дата регистрации</span>
                </div>
                <span>{formatDate(me.data.createdAt)}</span>
              </div>
              <div className={styles.row}>
                <div className={styles.row_title}>
                  <img src={GlobeClockIcon} alt="" />
                  <span>Временная зона</span>
                </div>
                <span>{me.data.timezone}</span>
              </div>
            </div>
          </div>
        </section>
      )}

      <ProfileActionButtons />

      <section className={styles.section}>
        <h2>Загруженные выписки</h2>
      </section>

      {imports.isPending &&
        [1, 2, 3].map((i) => <BankStatementSkeleton key={i} />)}
      {imports.isError && <div>{imports.error.message}</div>}
      {imports.data?.length === 0 && <span>Выписок пока нет</span>}
      {imports.data?.map((i) => (
        <BankStatement key={i.id} data={i} />
      ))}

      <section className={styles.section}></section>
    </div>
  );
}
