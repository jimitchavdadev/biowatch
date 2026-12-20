import { describe, expect, it } from 'vitest';
import { availabilityBadge, formatDowntime } from './reliability';

describe('BioWatch Reliability Helpers', () => {
  it('classifies fleet availability health bands', () => {
    expect(availabilityBadge(98.5)).toBe('HEALTHY');
    expect(availabilityBadge(85.0)).toBe('DEGRADED');
    expect(availabilityBadge(60.0)).toBe('CRITICAL');
  });

  it('formats downtime minutes cleanly', () => {
    expect(formatDowntime(45)).toBe('45m');
    expect(formatDowntime(135)).toBe('2h 15m');
  });
});
