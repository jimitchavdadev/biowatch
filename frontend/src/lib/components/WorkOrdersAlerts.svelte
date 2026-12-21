<script lang="ts">
  import type { AlertItem, Device, WorkOrder } from '$lib/types';

  interface Props {
    devices: Device[];
    workOrders: WorkOrder[];
    alerts: AlertItem[];
    busy: boolean;
    onCreateWorkOrder: (payload: {
      deviceId: string;
      title: string;
      priority: string;
      assignedTo: string;
    }) => Promise<boolean>;
    onUpdateWorkOrder: (id: string, status: 'IN_PROGRESS' | 'COMPLETED') => Promise<boolean>;
    onAckAlert: (id: string) => Promise<boolean>;
  }

  let { devices, workOrders, alerts, busy, onCreateWorkOrder, onUpdateWorkOrder, onAckAlert }: Props = $props();
  let showWOForm = $state(false);
  let woDeviceId = $state('');
  let woTitle = $state('');
  let woPriority = $state('NORMAL');
  let woAssignedTo = $state('Marcus Vance, BMET');

  $effect(() => {
    if (!woDeviceId && devices.length > 0) {
      woDeviceId = devices[0].id;
    }
  });

  async function submitWO(e: Event) {
    e.preventDefault();
    const ok = await onCreateWorkOrder({
      deviceId: woDeviceId,
      title: woTitle,
      priority: woPriority,
      assignedTo: woAssignedTo,
    });
    if (ok) {
      woTitle = '';
      showWOForm = false;
    }
  }
</script>

<div class="two-col">
  <section class="card">
    <div class="card-head">
      <h2>Technician Work Orders ({workOrders.length})</h2>
      <button type="button" class="btn-outline" onclick={() => (showWOForm = !showWOForm)}>
        {showWOForm ? 'Cancel' : '+ New Work Order'}
      </button>
    </div>

    {#if showWOForm}
      <form class="subform" onsubmit={submitWO}>
        <div class="field-row">
          <label for="wo-device">Device</label>
          <select id="wo-device" bind:value={woDeviceId} class="input">
            {#each devices as d}
              <option value={d.id}>{d.name}</option>
            {/each}
          </select>
        </div>
        <div class="field-row">
          <label for="wo-title">Title</label>
          <input id="wo-title" bind:value={woTitle} required placeholder="Inspect cooling manifold" class="input" />
        </div>
        <div class="grid-2">
          <div>
            <label for="wo-prio">Priority</label>
            <select id="wo-prio" bind:value={woPriority} class="input">
              <option value="NORMAL">NORMAL</option>
              <option value="HIGH">HIGH</option>
            </select>
          </div>
          <div>
            <label for="wo-assign">Assigned To</label>
            <input id="wo-assign" bind:value={woAssignedTo} required class="input" />
          </div>
        </div>
        <button type="submit" disabled={busy} class="btn-primary">Create Work Order</button>
      </form>
    {/if}

    {#if workOrders.length === 0}
      <p class="muted">No work orders recorded.</p>
    {:else}
      {#each workOrders as w}
        <div class="list-row">
          <div class="grow">
            <strong>{w.device_name}</strong> — {w.title}
            <div class="meta">{w.assigned_to} · {w.priority} · {w.status}</div>
          </div>
          <div class="btn-group">
            {#if w.status === 'OPEN'}
              <button type="button" disabled={busy} onclick={() => onUpdateWorkOrder(w.id, 'IN_PROGRESS')} class="btn-sm">Start</button>
            {/if}
            {#if w.status !== 'COMPLETED'}
              <button type="button" disabled={busy} onclick={() => onUpdateWorkOrder(w.id, 'COMPLETED')} class="btn-sm">Complete</button>
            {/if}
          </div>
        </div>
      {/each}
    {/if}
  </section>

  <section class="card">
    <h2>Threshold Alerts ({alerts.length})</h2>
    {#if alerts.length === 0}
      <p class="muted">No threshold alerts triggered.</p>
    {:else}
      {#each alerts as a}
        <div class="list-row">
          <div class="grow">
            <strong class="sev" data-crit={a.severity === 'CRITICAL'}>[{a.severity}]</strong> {a.device_name} — {a.message}
            <div class="meta">{a.acknowledged ? 'Acknowledged' : 'Unacknowledged'}</div>
          </div>
          {#if !a.acknowledged}
            <button type="button" disabled={busy} onclick={() => onAckAlert(a.id)} class="btn-sm">Acknowledge</button>
          {/if}
        </div>
      {/each}
    {/if}
  </section>
</div>
