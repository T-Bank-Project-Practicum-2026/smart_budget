import { Operation } from "../api/endpoints/getOperations";

export type DayGroup = {
  dateKey: string;
  title: string;
  total: number;
  items: Operation[];
};

const MONTHS = [
  "января",
  "февраля",
  "марта",
  "апреля",
  "мая",
  "июня",
  "июля",
  "августа",
  "сентября",
  "октября",
  "ноября",
  "декабря",
];

const toRub = (kopecks: string): number => Math.abs(Number(kopecks)) / 100;

const dateKeyOf = (iso: string): string => iso.slice(0, 10);

const titleOf = (dateKey: string): string => {
  const [, m, d] = dateKey.split("-").map(Number);
  return `${d} ${MONTHS[m - 1]}`;
};

export function groupOperationsByDay(items: Operation[]): DayGroup[] {
  const map = new Map<string, DayGroup>();

  for (const item of items) {
    const key = dateKeyOf(item.occurredAt);
    let group = map.get(key);
    if (!group) {
      group = { dateKey: key, title: titleOf(key), total: 0, items: [] };
      map.set(key, group);
    }
    group.items.push(item);
    group.total += toRub(item.amount);
  }

  const groups = Array.from(map.values());

  groups.sort((a, b) => b.dateKey.localeCompare(a.dateKey));

  for (const g of groups) {
    g.items.sort((a, b) => b.occurredAt.localeCompare(a.occurredAt));
  }

  return groups;
}

export function formatTime(iso: string): string {
  return new Date(iso).toLocaleTimeString("ru-RU", {
    hour: "2-digit",
    minute: "2-digit",
  });
}
