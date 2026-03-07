import { useState } from "react";
import { DEFAULT_IMPORT_TEXT } from "@/pages/dashboard/model/constants";

export function useImporterState() {
  const [importText, setImportText] = useState(DEFAULT_IMPORT_TEXT);

  return { importText, setImportText };
}
