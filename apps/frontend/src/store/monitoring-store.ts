import { create } from "zustand";

export type MonitoringTimeRangeLabel =
  | "Last 15 Minutes"
  | "Last 1 Hour"
  | "Last 6 Hours"
  | "Last 24 Hours"
  | "Last 7 Days";

export type MonitoringTimeRangeParam = "15m" | "1h" | "6h" | "24h" | "7d";

const RANGE_PARAM_MAP: Record<MonitoringTimeRangeLabel, MonitoringTimeRangeParam> = {
  "Last 15 Minutes": "15m",
  "Last 1 Hour": "1h",
  "Last 6 Hours": "6h",
  "Last 24 Hours": "24h",
  "Last 7 Days": "7d",
};

interface MonitoringStoreState {
  timeRangeLabel: MonitoringTimeRangeLabel;
  timeRangeParam: MonitoringTimeRangeParam;
  setTimeRange: (label: MonitoringTimeRangeLabel) => void;
}

export const useMonitoringStore = create<MonitoringStoreState>((set) => ({
  timeRangeLabel: "Last 1 Hour",
  timeRangeParam: "1h",
  setTimeRange: (label) =>
    set({
      timeRangeLabel: label,
      timeRangeParam: RANGE_PARAM_MAP[label] || "1h",
    }),
}));
