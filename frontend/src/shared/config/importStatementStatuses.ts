import CheckIcon from "@shared/ui/logo/check.svg";
import CalendarClockIcon from "@shared/ui/logo/calendar-clock.svg";
import XIcon from "@shared/ui/logo/x.svg";

export const DEFAULT_STATUS_INFO: StatementStatusInfo = {
  color: "#424242",
  icon: CheckIcon,
  title: "Неизвестно",
};

export const getStatementStatusInfo = (status: StatementStatus) => {
  return statementStatuses[status] ?? DEFAULT_STATUS_INFO;
};

export type StatementStatus = "completed" | "failed" | "processing";

export type StatementStatusInfo = {
  color: string;
  icon: string;
  title: string;
};

export const statementStatuses: Record<StatementStatus, StatementStatusInfo> = {
  completed: {
    color: "#30D158",
    icon: CheckIcon,
    title: "Успешно завершено",
  },
  processing: {
    color: "#FF9F0A",
    icon: CalendarClockIcon,
    title: "В обработке",
  },
  failed: {
    color: "#D63232",
    icon: XIcon,
    title: "Неуспешный",
  },
};
