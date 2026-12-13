const getKey = (key: string, type: "MUTATION" | "QUERY") =>
  `LIST_${key}_${type}`;

export const QueryKeys = {
  me: getKey("me", "QUERY"),
  imports: getKey("imports", "QUERY"),
  importTBank: getKey("importTBank", "MUTATION"),
  createGoal: getKey("crateGoal", "MUTATION"),
  progressGoal: getKey("progressGoal", "MUTATION"),
  deleteGoal: getKey("deleteGoal", "MUTATION"),
  goals: getKey("goals", "QUERY"),
  expenses: getKey("expenses", "QUERY"),
  operations: getKey("operations", "QUERY"),
  createOperation: getKey("createOperation", "MUTATION"),
  changeOperationCategory: getKey("changeOperationCategory", "MUTATION"),
};
