export interface Device {
  id: string;
  serialNumber: string;
  name: string;
  category: string;
  department: string;
  criticality: 'HIGH' | 'MEDIUM' | 'LOW';
  status: string;
  maxTempC: number;
  maxVibration: number;
  pmIntervalDays: number;
  pmDue: boolean;
}

export interface AlertItem {
  id: string;
  device_id: string;
  device_name: string;
  severity: string;
  message: string;
  acknowledged: boolean;
  created_at: string;
}

export interface WorkOrder {
  id: string;
  device_id: string;
  device_name: string;
  title: string;
  priority: string;
  assigned_to: string;
  status: 'OPEN' | 'IN_PROGRESS' | 'COMPLETED';
  created_at: string;
}

export interface ServiceRecord {
  id: string;
  device_id: string;
  device_name: string;
  service_type: string;
  technician: string;
  notes: string;
  downtime_minutes: number;
  performed_at: string;
}

export interface TelemetryPoint {
  recorded_at: string;
  device_id: string;
  device_name: string;
  temperature_c: number;
  vibration_mm_s: number;
  power_watts: number;
  pressure_kpa: number;
}

export interface DashboardData {
  summary: {
    totalDevices: number;
    onlineDevices: number;
    availabilityPercent: number;
    pmDueCount: number;
    openWorkOrders: number;
    unacknowledgedAlerts: number;
    totalDowntimeMins: number;
  };
  devices: Device[];
  alerts: AlertItem[];
  workOrders: WorkOrder[];
  serviceHistory: ServiceRecord[];
  telemetry: TelemetryPoint[];
}
