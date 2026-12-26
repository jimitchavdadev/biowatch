<script lang="ts">
  import type { Device } from '$lib/types';

  interface Props {
    devices: Device[];
    selectedDeviceId: string;
    busy: boolean;
    onIngest: (payload: {
      deviceId: string;
      temperatureC: number;
      vibrationMmS: number;
      powerWatts: number;
      pressureKpa: number;
    }) => Promise<boolean>;
    onLogService: (payload: {
      deviceId: string;
      serviceType: string;
      technician: string;
      notes: string;
      downtimeMinutes: number;
    }) => Promise<boolean>;
  }

  let { devices, selectedDeviceId = $bindable(), busy, onIngest, onLogService }: Props = $props();
  let tempC = $state(44.5);
  let vibrationMmS = $state(3.8);
  let powerWatts = $state(850);
  let pressureKpa = $state(101.2);

  let serviceType = $state('PREVENTIVE');
  let technician = $state('Elena Kovacs, BMET');
  let serviceNotes = $state('Calibrated sensors and replaced air filter');
  let downtimeMinutes = $state(25);

  async function submitTelemetry(e: Event) {
    e.preventDefault();
    await onIngest({
      deviceId: selectedDeviceId,
      temperatureC: Number(tempC),
      vibrationMmS: Number(vibrationMmS),
      powerWatts: Number(powerWatts),
      pressureKpa: Number(pressureKpa),
    });
  }

  async function submitService(e: Event) {
    e.preventDefault();
    await onLogService({
      deviceId: selectedDeviceId,
      serviceType,
      technician,
      notes: serviceNotes,
      downtimeMinutes: Number(downtimeMinutes),
    });
  }
</script>

<section class="card">
  <h2>Telemetry Ingestion &amp; PM Logging</h2>
  <div class="field-row">
    <label for="ops-device">Target Equipment</label>
    <select id="ops-device" bind:value={selectedDeviceId} class="input">
      {#each devices as d}
        <option value={d.id}>{d.name} ({d.serialNumber})</option>
      {/each}
    </select>
  </div>

  <form onsubmit={submitTelemetry} class="subform">
    <div class="grid-2">
      <div>
        <label for="tel-temp">Temperature (°C)</label>
        <input id="tel-temp" type="number" step="0.1" bind:value={tempC} required class="input" />
      </div>
      <div>
        <label for="tel-vib">Vibration (mm/s)</label>
        <input id="tel-vib" type="number" step="0.1" min="0" bind:value={vibrationMmS} required class="input" />
      </div>
      <div>
        <label for="tel-pwr">Power (W)</label>
        <input id="tel-pwr" type="number" min="0" bind:value={powerWatts} required class="input" />
      </div>
      <div>
        <label for="tel-pres">Pressure (kPa)</label>
        <input id="tel-pres" type="number" step="0.1" min="0" bind:value={pressureKpa} required class="input" />
      </div>
    </div>
    <button type="submit" disabled={busy || !selectedDeviceId} class="btn-primary">Ingest Telemetry</button>
  </form>

  <form onsubmit={submitService} class="divider-top">
    <div class="grid-2">
      <div>
        <label for="svc-type">Service Type</label>
        <select id="svc-type" bind:value={serviceType} class="input">
          <option value="PREVENTIVE">PREVENTIVE</option>
          <option value="CORRECTIVE">CORRECTIVE</option>
          <option value="CALIBRATION">CALIBRATION</option>
        </select>
      </div>
      <div>
        <label for="svc-down">Downtime (mins)</label>
        <input id="svc-down" type="number" min="0" bind:value={downtimeMinutes} required class="input" />
      </div>
    </div>
    <div class="field-row">
      <label for="svc-tech">Technician</label>
      <input id="svc-tech" bind:value={technician} required class="input" />
    </div>
    <div class="field-row">
      <label for="svc-notes">Service Notes</label>
      <input id="svc-notes" bind:value={serviceNotes} required class="input" />
    </div>
    <button type="submit" disabled={busy || !selectedDeviceId} class="btn-outline full-w">Log Maintenance Service</button>
  </form>
</section>
