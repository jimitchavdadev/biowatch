<script lang="ts">
  import type { Device } from '$lib/types';

  interface Props {
    devices: Device[];
    busy: boolean;
    onCreateDevice: (payload: {
      serialNumber: string;
      name: string;
      category: string;
      department: string;
      criticality: string;
      maxTempC: number;
      maxVibration: number;
      pmIntervalDays: number;
    }) => Promise<boolean>;
  }

  let { devices, busy, onCreateDevice }: Props = $props();
  let query = $state('');
  let showForm = $state(false);
  let serialNumber = $state('');
  let name = $state('');
  let category = $state('Monitoring');
  let department = $state('ICU-A');
  let criticality = $state('HIGH');
  let maxTempC = $state(40);
  let maxVibration = $state(3.5);
  let pmIntervalDays = $state(90);

  let filtered = $derived(
    devices.filter((d) => {
      const q = query.trim().toLowerCase();
      if (!q) return true;
      return (
        d.name.toLowerCase().includes(q) ||
        d.serialNumber.toLowerCase().includes(q) ||
        d.department.toLowerCase().includes(q)
      );
    })
  );

  async function submit(e: Event) {
    e.preventDefault();
    const ok = await onCreateDevice({
      serialNumber,
      name,
      category,
      department,
      criticality,
      maxTempC: Number(maxTempC),
      maxVibration: Number(maxVibration),
      pmIntervalDays: Number(pmIntervalDays),
    });
    if (ok) {
      serialNumber = '';
      name = '';
      showForm = false;
    }
  }
</script>

<section class="card">
  <div class="card-head">
    <h2>Device Registry ({filtered.length})</h2>
    <button type="button" class="btn-outline" onclick={() => (showForm = !showForm)}>
      {showForm ? 'Cancel' : '+ Register Device'}
    </button>
  </div>

  <div class="field-row">
    <label for="device-search" class="sr-only">Filter devices</label>
    <input id="device-search" bind:value={query} placeholder="Search name, serial, or department..." class="input" />
  </div>

  {#if showForm}
    <form class="subform" onsubmit={submit}>
      <div class="grid-2">
        <div>
          <label for="dev-serial">Serial Number</label>
          <input id="dev-serial" bind:value={serialNumber} required placeholder="PUMP-ICU-09" class="input" />
        </div>
        <div>
          <label for="dev-name">Device Name</label>
          <input id="dev-name" bind:value={name} required placeholder="Alaris Infusion Pump" class="input" />
        </div>
        <div>
          <label for="dev-cat">Category</label>
          <input id="dev-cat" bind:value={category} required class="input" />
        </div>
        <div>
          <label for="dev-dept">Department</label>
          <input id="dev-dept" bind:value={department} required class="input" />
        </div>
        <div>
          <label for="dev-crit">Criticality</label>
          <select id="dev-crit" bind:value={criticality} class="input">
            <option value="HIGH">HIGH</option>
            <option value="MEDIUM">MEDIUM</option>
            <option value="LOW">LOW</option>
          </select>
        </div>
        <div>
          <label for="dev-pm">PM Interval (days)</label>
          <input id="dev-pm" type="number" min="1" max="3650" bind:value={pmIntervalDays} class="input" />
        </div>
        <div>
          <label for="dev-temp">Max Temp (°C)</label>
          <input id="dev-temp" type="number" step="0.1" min="1" max="200" bind:value={maxTempC} class="input" />
        </div>
        <div>
          <label for="dev-vib">Max Vibration (mm/s)</label>
          <input id="dev-vib" type="number" step="0.1" min="0.1" max="100" bind:value={maxVibration} class="input" />
        </div>
      </div>
      <button type="submit" disabled={busy} class="btn-primary">Save Device</button>
    </form>
  {/if}

  {#if filtered.length === 0}
    <p class="muted">No matching devices found.</p>
  {:else}
    {#each filtered as d}
      <div class="list-row">
        <div>
          <strong>{d.name}</strong> <span class="muted">({d.serialNumber})</span>
          <div class="meta">{d.department} · {d.category} · {d.criticality} · {d.pmDue ? 'PM DUE' : 'PM OK'}</div>
        </div>
        <span class="status-pill" data-online={d.status === 'ONLINE'}>{d.status}</span>
      </div>
    {/each}
  {/if}
</section>
