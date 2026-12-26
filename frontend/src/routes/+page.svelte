<script lang="ts">
  import { onMount } from 'svelte';
  import {
    acknowledgeAlert,
    createDevice,
    createWorkOrder,
    fetchDashboard,
    ingestTelemetry,
    recordService,
    updateWorkOrderStatus,
  } from '$lib/api';
  import DeviceRegistry from '$lib/components/DeviceRegistry.svelte';
  import HistoryPanels from '$lib/components/HistoryPanels.svelte';
  import TelemetryPanel from '$lib/components/TelemetryPanel.svelte';
  import WorkOrdersAlerts from '$lib/components/WorkOrdersAlerts.svelte';
  import { availabilityBadge, formatDowntime } from '$lib/reliability';
  import type { DashboardData } from '$lib/types';

  let data = $state<DashboardData | null>(null);
  let selectedDeviceId = $state('');
  let statusMsg = $state('');
  let errorMsg = $state('');
  let loading = $state(true);
  let busy = $state(false);

  let badge = $derived(data ? availabilityBadge(data.summary.availabilityPercent) : 'HEALTHY');

  async function refresh() {
    errorMsg = '';
    try {
      const json = await fetchDashboard();
      data = json;
      if (!selectedDeviceId && json.devices.length > 0) {
        selectedDeviceId = json.devices[0].id;
      }
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Failed to load BioWatch dashboard';
    } finally {
      loading = false;
    }
  }

  async function runAction(msg: string | ((res: any) => string), fn: () => Promise<any>): Promise<boolean> {
    busy = true;
    errorMsg = '';
    statusMsg = '';
    try {
      const res = await fn();
      statusMsg = typeof msg === 'function' ? msg(res) : msg;
      await refresh();
      return true;
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Operation failed';
      return false;
    } finally {
      busy = false;
    }
  }

  onMount(() => {
    void refresh();
  });
</script>

<main class="shell">
  <header class="topbar">
    <div>
      <h1>BioWatch Medical Equipment Reliability</h1>
      <p class="subtitle">TimescaleDB Telemetry · Threshold Alerts · Preventive Maintenance · Work Orders</p>
    </div>
    {#if statusMsg}
      <span class="toast" role="status">{statusMsg}</span>
    {/if}
  </header>

  {#if errorMsg}
    <div class="error-banner" role="alert">{errorMsg}</div>
  {/if}

  {#if loading}
    <p class="muted">Loading BioWatch telemetry and equipment registry...</p>
  {:else if data}
    <section class="kpi-grid">
      <div class="kpi"><div class="kpi-label">AVAILABILITY ({badge})</div><div class="kpi-val accent">{data.summary.availabilityPercent}%</div></div>
      <div class="kpi"><div class="kpi-label">ONLINE DEVICES</div><div class="kpi-val">{data.summary.onlineDevices}/{data.summary.totalDevices}</div></div>
      <div class="kpi"><div class="kpi-label">PM DUE</div><div class="kpi-val warn">{data.summary.pmDueCount}</div></div>
      <div class="kpi"><div class="kpi-label">OPEN WORK ORDERS</div><div class="kpi-val">{data.summary.openWorkOrders}</div></div>
      <div class="kpi"><div class="kpi-label">UNACK ALERTS</div><div class="kpi-val warn">{data.summary.unacknowledgedAlerts}</div></div>
      <div class="kpi"><div class="kpi-label">TOTAL DOWNTIME</div><div class="kpi-val">{formatDowntime(data.summary.totalDowntimeMins)}</div></div>
    </section>

    <div class="two-col">
      <DeviceRegistry
        devices={data.devices}
        {busy}
        onCreateDevice={(p) => runAction('Device registered', () => createDevice(p))}
      />
      <TelemetryPanel
        devices={data.devices}
        bind:selectedDeviceId
        {busy}
        onIngest={(p) => runAction((r) => (r.alertTriggered ? `Alert triggered (${r.severity})` : 'Telemetry ingested'), () => ingestTelemetry(p))}
        onLogService={(p) => runAction('Service record saved', () => recordService(p))}
      />
    </div>

    <WorkOrdersAlerts
      devices={data.devices}
      workOrders={data.workOrders}
      alerts={data.alerts}
      {busy}
      onCreateWorkOrder={(p) => runAction('Work order created', () => createWorkOrder(p))}
      onUpdateWorkOrder={(id, st) => runAction(`Work order marked ${st}`, () => updateWorkOrderStatus(id, st))}
      onAckAlert={(id) => runAction('Alert acknowledged', () => acknowledgeAlert(id))}
    />

    <HistoryPanels telemetry={data.telemetry} serviceHistory={data.serviceHistory} />
  {/if}
</main>

<style>
  :global(*) { box-sizing: border-box; }
  :global(body) { margin: 0; font-family: system-ui, -apple-system, sans-serif; color: #0f172a; background: #f8fafc; }
  .shell { max-width: 1200px; margin: 0 auto; padding: 20px; }
  .topbar { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 16px; }
  h1 { margin: 0; font-size: 24px; }
  :global(h2) { margin: 0 0 12px; font-size: 16px; }
  .subtitle { margin: 4px 0 0; color: #475569; font-size: 13px; }
  .toast { background: #ccfbf1; color: #115e59; padding: 6px 12px; border-radius: 999px; font-size: 12px; font-weight: 700; }
  .error-banner { background: #ffe4e6; color: #9f1239; border: 1px solid #fecdd3; padding: 10px 14px; border-radius: 8px; margin-bottom: 16px; font-size: 13px; font-weight: 600; }
  .kpi-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 12px; margin-bottom: 16px; }
  .kpi, :global(.card) { background: #fff; border: 1px solid #e2e8f0; border-radius: 10px; padding: 14px; min-width: 0; }
  .kpi-label { font-size: 11px; color: #475569; font-weight: 600; }
  .kpi-val { font-size: 22px; font-weight: 700; margin-top: 4px; }
  .accent { color: #0f766e; }
  .warn { color: #be123c; }
  :global(.two-col) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; margin-bottom: 16px; }
  :global(.card-head) { display: flex; justify-content: space-between; align-items: center; gap: 8px; margin-bottom: 10px; }
  :global(.card-head h2) { margin: 0; }
  :global(.grid-2) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; margin-bottom: 10px; }
  :global(.field-row) { margin-bottom: 10px; }
  :global(label) { display: block; font-size: 12px; font-weight: 600; color: #334155; margin-bottom: 4px; }
  :global(.sr-only) { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0,0,0,0); }
  :global(.input) { width: 100%; padding: 8px; border: 1px solid #cbd5e1; border-radius: 6px; font-size: 13px; background: #fff; }
  :global(.subform) { background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 8px; padding: 10px; margin-bottom: 12px; }
  :global(.divider-top) { border-top: 1px solid #e2e8f0; padding-top: 12px; margin-top: 12px; }
  :global(.btn-primary) { background: #0f766e; color: #fff; border: none; border-radius: 8px; padding: 8px 14px; cursor: pointer; width: 100%; font-weight: 600; }
  :global(.btn-outline) { background: #fff; color: #0f766e; border: 1px solid #0f766e; border-radius: 8px; padding: 6px 12px; cursor: pointer; font-weight: 600; }
  :global(.full-w) { width: 100%; }
  :global(.btn-sm) { padding: 4px 8px; border: 1px solid #0f766e; color: #0f766e; background: #fff; border-radius: 6px; cursor: pointer; font-size: 12px; }
  :global(.btn-group) { display: flex; gap: 6px; flex-shrink: 0; }
  :global(.list-row) { display: flex; justify-content: space-between; align-items: center; gap: 8px; padding: 8px 0; border-bottom: 1px solid #f1f5f9; font-size: 13px; }
  :global(.grow) { min-width: 0; overflow-wrap: anywhere; }
  :global(.meta) { font-size: 11px; color: #475569; margin-top: 2px; }
  :global(.muted) { color: #64748b; font-size: 13px; }
  :global(.status-pill) { font-weight: 700; font-size: 12px; color: #be123c; flex-shrink: 0; }
  :global(.status-pill[data-online="true"]) { color: #0f766e; }
  :global(.sev) { color: #b45309; }
  :global(.sev[data-crit="true"]) { color: #be123c; }
  :global(.table-wrap) { overflow-x: auto; }
  :global(table) { width: 100%; border-collapse: collapse; font-size: 12px; }
  :global(th), :global(td) { text-align: left; padding: 6px 8px; border-bottom: 1px solid #f1f5f9; white-space: nowrap; }
  @media (max-width: 900px) {
    :global(.two-col), :global(.grid-2) { grid-template-columns: 1fr; }
    .shell { padding: 14px; }
  }
</style>
