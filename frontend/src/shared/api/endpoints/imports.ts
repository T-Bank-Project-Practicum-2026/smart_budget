import { StatementStatus } from "@/shared/config/importStatementStatuses";
import { GET } from "../client";

export type ImportError = {
  line: number;
  message: string;
};

export type Import = {
  conflictRows: number;
  createdAt: string;
  duplicateRows: number;
  errors: ImportError[];
  errorsTruncated: boolean;
  failedRows: number;
  fileHash: string;
  fileName: string;
  finishedAt: string;
  id: string;
  importedRows: number;
  skippedRows: number;
  status: StatementStatus;
  totalRows: number;
};

export function imports(accountId: string) {
  return GET<Import[]>("/v1/imports", accountId);
}
