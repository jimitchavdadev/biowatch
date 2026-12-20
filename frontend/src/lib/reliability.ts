export function availabilityBadge(pct: number): 'HEALTHY' | 'DEGRADED' | 'CRITICAL' {
  if (pct >= 95) return 'HEALTHY';
  if (pct >= 80) return 'DEGRADED';
  return 'CRITICAL';
}

export function formatDowntime(minutes: number): string {
  if (minutes < 60) return `${minutes}m`;
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  return `${h}h ${m}m`;
}
