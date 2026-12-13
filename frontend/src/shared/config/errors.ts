export const ERROR_MESSAGES: Record<string, string> = {
  account_changed: "Аккаунт изменился, обновите страницу",
  account_exists: "Пользователь с такой почтой уже существует",
  deadline_in_past: "Срок цели не может быть в прошлом",
  expense_overflow: "Сумма расходов слишком большая",
  file_too_large: "Файл слишком большой",
  goal_limit_exceeded: "Превышен лимит цели",
  goal_not_found: "Цель не найдена",
  idempotency_conflict: "Запрос уже выполнялся с другими данными",
  import_in_progress: "Импорт уже выполняется",
  import_not_found: "Импорт не найден",
  invalid_budget: "Некорректный план бюджета",
  invalid_credentials: "Неверная почта или пароль",
  invalid_cursor: "Некорректный курсор страницы",
  invalid_email: "Некорректная почта",
  invalid_goal_amount: "Некорректная сумма цели",
  invalid_goal_name: "Некорректное название цели",
  invalid_idempotency_key: "Некорректный ключ запроса",
  invalid_operation: "Некорректная операция",
  invalid_password: "Пароль не подходит под требования",
  invalid_request: "Некорректный запрос",
  invalid_timezone: "Некорректная временная зона",
  max_goals_reached: "Достигнут максимум целей",
  offline: "Нет соединения с интернетом",
  operation_not_found: "Операция не найдена",
  too_many_attempts: "Слишком много попыток, попробуйте позже",
  unknown_category: "Неизвестная категория",
};

export const DEFAULT_ERROR_MESSAGE = "Что-то пошло не так, попробуйте ещё раз";

export function translateError(error: {
  message: string;
  code?: string | null;
}) {
  return ERROR_MESSAGES[error.code ?? error.message] ?? DEFAULT_ERROR_MESSAGE;
}
