import { env } from '$env/dynamic/public';
import type { DashboardData } from './types';

function apiBase(): string {
  return (env.PUBLIC_API_BASE || 'http://localhost:8106/api').replace(/\/$/, '');
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${apiBase()}${path}`, init);
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(body.error || `Request failed (${res.status})`);
  }
  return body as T;
}

export function fetchDashboard(): Promise<DashboardData> {
  return request<DashboardData>('/dashboard');
}

export function createDevice(payload: {
  serialNumber: string;
  name: string;
  category: string;
  department: string;
  criticality: string;
  maxTempC: number;
  maxVibration: number;
  pmIntervalDays: number;
}) {
  return request('/devices', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function ingestTelemetry(payload: {
  deviceId: string;
  temperatureC: number;
  vibrationMmS: number;
  powerWatts: number;
  pressureKpa: number;
}) {
  return request<{ ingested: boolean; alertTriggered: boolean; severity: string }>('/telemetry', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function createWorkOrder(payload: {
  deviceId: string;
  title: string;
  priority: string;
  assignedTo: string;
}) {
  return request('/work-orders', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function updateWorkOrderStatus(id: string, status: 'IN_PROGRESS' | 'COMPLETED') {
  return request(`/work-orders/${id}/status`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ status }),
  });
}

export function acknowledgeAlert(id: string) {
  return request(`/alerts/${id}/ack`, { method: 'PATCH' });
}

export function recordService(payload: {
  deviceId: string;
  serviceType: string;
  technician: string;
  notes: string;
  downtimeMinutes: number;
}) {
  return request('/service-history', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}
