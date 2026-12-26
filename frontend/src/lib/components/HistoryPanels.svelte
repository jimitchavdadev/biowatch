<script lang="ts">
  import type { ServiceRecord, TelemetryPoint } from '$lib/types';

  interface Props {
    telemetry: TelemetryPoint[];
    serviceHistory: ServiceRecord[];
  }

  let { telemetry, serviceHistory }: Props = $props();
</script>

<div class="two-col">
  <section class="card">
    <h2>Recent Telemetry Stream ({telemetry.length})</h2>
    {#if telemetry.length === 0}
      <p class="muted">No telemetry readings ingested yet.</p>
    {:else}
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Device</th>
              <th>Temp (°C)</th>
              <th>Vib (mm/s)</th>
              <th>Power (W)</th>
              <th>Pressure (kPa)</th>
            </tr>
          </thead>
          <tbody>
            {#each telemetry as t}
              <tr>
                <td>{t.device_name}</td>
                <td>{t.temperature_c}</td>
                <td>{t.vibration_mm_s}</td>
                <td>{t.power_watts}</td>
                <td>{t.pressure_kpa}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </section>

  <section class="card">
    <h2>Service History ({serviceHistory.length})</h2>
    {#if serviceHistory.length === 0}
      <p class="muted">No maintenance service records yet.</p>
    {:else}
      {#each serviceHistory as s}
        <div class="list-row">
          <div>
            <strong>{s.device_name}</strong> · {s.service_type}
            <div class="meta">{s.technician} · {s.downtime_minutes}m downtime — {s.notes}</div>
          </div>
        </div>
      {/each}
    {/if}
  </section>
</div>
