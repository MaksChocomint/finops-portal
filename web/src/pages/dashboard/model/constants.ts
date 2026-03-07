export const DEFAULT_LOGIN_EMAIL = "analyst@finops.local";
export const DEFAULT_LOGIN_PASSWORD = "analyst123";

export const DEFAULT_IMPORT_TEXT = JSON.stringify(
  {
    rows: [
      { productCode: "Nova Pay", metricCode: "revenue", value: 21000000, date: new Date().toISOString().slice(0, 10) },
      { productCode: "Aurora Suite", metricCode: "churn", value: 2.9, date: new Date().toISOString().slice(0, 10) },
    ],
  },
  null,
  2,
);
