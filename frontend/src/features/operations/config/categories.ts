const BASE_ICONS_URL = "/icons";

export type Category = {
  id: string;
  name: string;
  color: string;
};

export const CATEGORIES: Category[] = [
  { id: "duty_free", name: "Duty Free", color: "#0EA5E9" },
  { id: "flights", name: "Авиабилеты", color: "#0284C7" },
  { id: "auto", name: "Автоуслуги", color: "#475569" },
  { id: "gadgets", name: "Гаджеты и техника", color: "#4F46E5" },
  { id: "kids", name: "Детские товары", color: "#F59E0B" },
  { id: "trains", name: "Ж/д билеты", color: "#0369A1" },
  { id: "pets", name: "Животные", color: "#84CC16" },
  { id: "fuel", name: "Заправки", color: "#B45309" },
  { id: "art", name: "Искусство", color: "#A855F7" },
  { id: "carsharing", name: "Каршеринг", color: "#1D4ED8" },
  { id: "cinema", name: "Кино", color: "#E11D48" },
  { id: "books", name: "Книги и канцтовары", color: "#D97706" },
  { id: "cosmetics", name: "Косметика", color: "#EC4899" },
  { id: "beauty", name: "Красота", color: "#F43F5E" },
  { id: "music", name: "Музыка", color: "#8B5CF6" },
  { id: "education", name: "Образование", color: "#10B981" },
  { id: "streaming", name: "Онлайн-кинотеатры", color: "#BE123C" },
  { id: "toll_roads", name: "Платные дороги", color: "#64748B" },
  { id: "gifts", name: "Подарки и творчество", color: "#F97316" },
  { id: "home_repair", name: "Ремонт и мебель", color: "#78716C" },
  { id: "sport", name: "Спорттовары", color: "#059669" },
  { id: "taxi", name: "Такси", color: "#EAB308" },
  { id: "fitness", name: "Тренировки", color: "#14B8A6" },
  { id: "fastfood", name: "Фастфуд", color: "#EA580C" },
  { id: "flowers", name: "Цветы", color: "#FB7185" },
  { id: "digital", name: "Цифровые товары", color: "#6366F1" },
  { id: "groceries", name: "Супермаркеты", color: "#16A34A" },
  { id: "dining", name: "Кафе и рестораны", color: "#EA580C" },
  { id: "transport", name: "Транспорт", color: "#2563EB" },
  { id: "health", name: "Здоровье", color: "#DC2626" },
  { id: "shopping", name: "Покупки", color: "#9333EA" },
  { id: "entertainment", name: "Развлечения", color: "#DB2777" },
  { id: "other", name: "Прочее", color: "#64748B" },
];

export const CATEGORIES_BY_NAME = Object.fromEntries(
  CATEGORIES.map((c) => [c.id, { name: c.name, color: c.color }]),
) as Record<string, { name: string; color: string }>;

export const DEFAULT_CATEGORY = {
  name: "Неизвестно",
  color: "#484848",
} as const;

export const getCategoryIconUrl = (id?: string | null) => {
  if (!id || !(id in CATEGORIES_BY_NAME)) {
    return `${BASE_ICONS_URL}/uncategorized.svg`;
  }
  return `${BASE_ICONS_URL}/${id}.svg`;
};

export const getCategory = (id?: string | null) =>
  id && id in CATEGORIES_BY_NAME ? CATEGORIES_BY_NAME[id] : DEFAULT_CATEGORY;
