<script lang="ts">
  import { onMount } from 'svelte';
  import { availabilityBadge, formatDowntime } from '$lib/reliability';

  const API_BASE = 'http://localhost:8106/api';

  interface DashboardData {
    summary: {
      totalDevices: number;
      onlineDevices: number;
      availabilityPercent: number;
      pmDueCount: number;
      openWorkOrders: number;
      totalDowntimeMins: number;
    };
    devices: Array<{
      id: string;
      serialNumber: string;
      name: string;
      category: string;
      department: string;
      criticality: string;
      status: string;
      pmDue: boolean;
    }>;
    alerts: Array<{ id: string; device_name: string; severity: string; message: string }>;
    workOrders: Array<{ id: string; device_name: string; title: string; priority: string; assigned_to: string; status: string }>;
    serviceHistory: Array<{ id: string; device_name: string; service_type: string; technician: string; notes: string; downtime_minutes: number }>;
  }

  let data = $state<DashboardData | null>(null);
  let statusMsg = $state('');
  let selectedDeviceId = $state('');
  let tempC = $state(44.5);
  let vibrationMmS = $state(3.8);
  let powerWatts = $state(850);
  let pressureKpa = $state(101.2);

  let serviceType = $state('PREVENTIVE');
  let technician = $state('Elena Kovacs, BMET');
  let serviceNotes = $state('Calibrated sensors and replaced air filter');
  let downtimeMinutes = $state(25);

  let badge = $derived(data ? availabilityBadge(data.summary.availabilityPercent) : 'HEALTHY');

  async function loadDashboard() {
    const res = await fetch(`${API_BASE}/dashboard`);
    const json: DashboardData = await res.json();
    data = json;
    if (!selectedDeviceId && json.devices.length > 0) {
      selectedDeviceId = json.devices[0].id;
    }
  }

  async function ingestTelemetry() {
    const res = await fetch(`${API_BASE}/telemetry`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        deviceId: selectedDeviceId,
        temperatureC: Number(tempC),
        vibrationMmS: Number(vibrationMmS),
        powerWatts: Number(powerWatts),
        pressureKpa: Number(pressureKpa),
      }),
    });
    const out = await res.json();
    statusMsg = out.alertTriggered ? `Alert triggered (${out.severity})` : 'Telemetry ingested';
    await loadDashboard();
  }

  async function updateWorkOrder(id: string, status: string) {
    await fetch(`${API_BASE}/work-orders/${id}/status`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ status }),
    });
    statusMsg = `Work order marked ${status}`;
    await loadDashboard();
  }

  async function logService() {
    await fetch(`${API_BASE}/service-history`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        deviceId: selectedDeviceId,
        serviceType,
        technician,
        notes: serviceNotes,
        downtimeMinutes: Number(downtimeMinutes),
      }),
    });
    statusMsg = 'Service record saved';
    await loadDashboard();
  }

  onMount(() => {
    void loadDashboard();
  });
</script>

<div style="max-width:1200px;margin:0 auto;padding:24px;font-family:system-ui,sans-serif;color:#0f172a;">
  <header style="display:flex;justify-content:space-between;align-items:center;margin-bottom:20px;">
    <div>
      <h1 style="margin:0;font-size:24px;">BioWatch Medical Equipment Reliability</h1>
      <p style="margin:4px 0 0;color:#475569;font-size:13px;">TimescaleDB Telemetry · Threshold Alerts · Preventive Maintenance · Work Orders</p>
    </div>
    {#if statusMsg}
      <span style="background:#ccfbf1;color:#115e59;padding:6px 12px;border-radius:999px;font-size:12px;font-weight:700;">{statusMsg}</span>
    {/if}
  </header>

  {#if data}
    <section style="display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:12px;margin-bottom:20px;">
      <div style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:12px;">
        <div style="font-size:11px;color:#64748b;">AVAILABILITY ({badge})</div>
        <div style="font-size:22px;font-weight:700;color:#0f766e;">{data.summary.availabilityPercent}%</div>
      </div>
      <div style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:12px;">
        <div style="font-size:11px;color:#64748b;">ONLINE DEVICES</div>
        <div style="font-size:22px;font-weight:700;">{data.summary.onlineDevices}/{data.summary.totalDevices}</div>
      </div>
      <div style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:12px;">
        <div style="font-size:11px;color:#64748b;">PM DUE</div>
        <div style="font-size:22px;font-weight:700;color:#be123c;">{data.summary.pmDueCount}</div>
      </div>
      <div style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:12px;">
        <div style="font-size:11px;color:#64748b;">OPEN WORK ORDERS</div>
        <div style="font-size:22px;font-weight:700;">{data.summary.openWorkOrders}</div>
      </div>
      <div style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:12px;">
        <div style="font-size:11px;color:#64748b;">TOTAL DOWNTIME</div>
        <div style="font-size:22px;font-weight:700;">{formatDowntime(data.summary.totalDowntimeMins)}</div>
      </div>
    </section>

    <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-bottom:16px;">
      <section style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:16px;">
        <h2 style="margin-top:0;font-size:16px;">Device Registry</h2>
        {#each data.devices as d}
          <div style="display:flex;justify-content:space-between;padding:8px 0;border-bottom:1px solid #f1f5f9;font-size:13px;">
            <div>
              <strong>{d.name}</strong> ({d.serialNumber})
              <div style="font-size:11px;color:#64748b;">{d.department} · {d.category} · {d.pmDue ? 'PM DUE' : 'PM OK'}</div>
            </div>
            <span style="font-weight:700;color:{d.status === 'ONLINE' ? '#0f766e' : '#be123c'};">{d.status}</span>
          </div>
        {/each}
      </section>

      <section style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:16px;">
        <h2 style="margin-top:0;font-size:16px;">Telemetry Ingestion &amp; PM Logging</h2>
        <select bind:value={selectedDeviceId} style="width:100%;padding:8px;margin-bottom:8px;">
          {#each data.devices as d}
            <option value={d.id}>{d.name}</option>
          {/each}
        </select>
        <div style="display:grid;grid-template-columns:1fr 1fr;gap:8px;margin-bottom:8px;">
          <input type="number" step="0.1" bind:value={tempC} placeholder="Temp C" style="padding:8px;" />
          <input type="number" step="0.1" bind:value={vibrationMmS} placeholder="Vibration mm/s" style="padding:8px;" />
          <input type="number" bind:value={powerWatts} placeholder="Power W" style="padding:8px;" />
          <input type="number" step="0.1" bind:value={pressureKpa} placeholder="Pressure kPa" style="padding:8px;" />
        </div>
        <button onclick={ingestTelemetry} style="background:#0f766e;color:#fff;border:none;border-radius:8px;padding:8px 14px;cursor:pointer;width:100%;margin-bottom:12px;">Ingest Telemetry</button>

        <div style="border-top:1px solid #e2e8f0;padding-top:10px;">
          <div style="display:flex;gap:8px;margin-bottom:8px;">
            <select bind:value={serviceType} style="padding:6px;flex:1;">
              <option value="PREVENTIVE">PREVENTIVE</option>
              <option value="CORRECTIVE">CORRECTIVE</option>
              <option value="CALIBRATION">CALIBRATION</option>
            </select>
            <input type="number" bind:value={downtimeMinutes} placeholder="Downtime mins" style="padding:6px;width:110px;" />
          </div>
          <input bind:value={serviceNotes} placeholder="Service notes" style="width:100%;padding:6px;margin-bottom:8px;box-sizing:border-box;" />
          <button onclick={logService} style="background:#fff;color:#0f766e;border:1px solid #0f766e;border-radius:8px;padding:6px 12px;cursor:pointer;width:100%;">Log Maintenance Service</button>
        </div>
      </section>
    </div>

    <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;">
      <section style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:16px;">
        <h2 style="margin-top:0;font-size:16px;">Technician Work Orders ({data.workOrders.length})</h2>
        {#each data.workOrders as w}
          <div style="display:flex;justify-content:space-between;align-items:center;padding:8px 0;border-bottom:1px solid #f1f5f9;font-size:13px;">
            <div>
              <strong>{w.device_name}</strong> — {w.title}
              <div style="font-size:11px;color:#64748b;">{w.assigned_to} · {w.status}</div>
            </div>
            {#if w.status !== 'COMPLETED'}
              <button onclick={() => updateWorkOrder(w.id, 'COMPLETED')} style="padding:4px 8px;border:1px solid #0f766e;color:#0f766e;background:#fff;border-radius:6px;cursor:pointer;">Complete</button>
            {/if}
          </div>
        {/each}
      </section>

      <section style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:16px;">
        <h2 style="margin-top:0;font-size:16px;">Threshold Alerts ({data.alerts.length})</h2>
        {#each data.alerts as a}
          <div style="padding:8px 0;border-bottom:1px solid #f1f5f9;font-size:13px;">
            <strong style="color:{a.severity === 'CRITICAL' ? '#be123c' : '#b45309'};">[{a.severity}]</strong> {a.device_name} — {a.message}
          </div>
        {/each}
      </section>
    </div>
  {/if}
</div>
