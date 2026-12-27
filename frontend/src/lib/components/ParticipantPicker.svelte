<script lang="ts">
	import { Search } from 'lucide-svelte';
	import Pager from './Pager.svelte';

	type Student = { id: string; name: string; email: string; class_name?: string };
	let { students, selected = $bindable() }: { students: Student[]; selected: Set<string> } = $props();

	let search = $state('');
	let page = $state(1);

	let classes = $derived.by(() => {
		const groups = new Map<string, string[]>();
		for (const s of students) groups.set(s.class_name ?? '', [...(groups.get(s.class_name ?? '') ?? []), s.id]);
		return [...groups].sort(([a], [b]) => (a ? 0 : 1) - (b ? 0 : 1) || a.localeCompare(b, 'id', { numeric: true }));
	});
	let hasClasses = $derived(classes.some(([name]) => name));
	let matches = $derived(students.filter((s) => `${s.name} ${s.email} ${s.class_name ?? ''}`.toLowerCase().includes(search.trim().toLowerCase())));

	function set(ids: string[], on: boolean) {
		const next = new Set(selected);
		for (const id of ids) next[on ? 'add' : 'delete'](id);
		selected = next;
	}
</script>

<div class="space-y-5">
	{#if hasClasses}
		<fieldset>
			<legend class="mb-2 text-sm font-semibold">Pilih per kelas</legend>
			<div class="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-4">
				{#each classes as [name, ids] (name)}
					{@const picked = ids.filter((id) => selected.has(id)).length}
					<label class="flex cursor-pointer items-center gap-3 rounded-xl border px-3.5 py-2.5 transition-ui {picked ? 'border-primary bg-primary/6' : 'border-border hover:border-primary/50'}">
						<input type="checkbox" checked={picked === ids.length} indeterminate={picked > 0 && picked < ids.length} onchange={(e) => set(ids, e.currentTarget.checked)} class="h-5 w-5 shrink-0 accent-primary" />
						<span class="min-w-0">
							<span class="block truncate text-sm font-semibold">{name || 'Tanpa kelas'}</span>
							<span class="block text-xs text-muted-foreground tabular-nums">{picked ? `${picked} dari ` : ''}{ids.length} siswa</span>
						</span>
					</label>
				{/each}
			</div>
		</fieldset>
	{/if}

	<div class="space-y-3">
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div class="relative flex-1">
				<Search class="pointer-events-none absolute top-3.5 left-3.5 h-4 w-4 text-muted-foreground" />
				<input type="search" aria-label="Cari siswa" bind:value={search} oninput={() => (page = 1)} placeholder="Cari nama, NIS, email, atau kelas" class="field pl-10" />
			</div>
			<p class="text-sm text-muted-foreground tabular-nums"><span class="font-semibold text-foreground">{selected.size}</span> siswa terpilih</p>
		</div>

		<div class="divide-y divide-border overflow-hidden rounded-2xl border border-border">
			{#each matches.slice((page - 1) * 50, page * 50) as s (s.id)}
				<label class="flex cursor-pointer items-center gap-3 px-4 py-3 transition-ui hover:bg-muted/40 {selected.has(s.id) ? 'bg-primary/5' : ''}">
					<input type="checkbox" checked={selected.has(s.id)} onchange={(e) => set([s.id], e.currentTarget.checked)} class="h-5 w-5 shrink-0 accent-primary" />
					<span class="min-w-0 flex-1">
						<span class="block truncate text-sm font-semibold">{s.name}</span>
						<span class="block truncate text-xs text-muted-foreground">{s.email}</span>
					</span>
					{#if s.class_name}<span class="shrink-0 text-sm text-muted-foreground">{s.class_name}</span>{/if}
				</label>
			{:else}
				<p class="px-6 py-12 text-center text-sm text-muted-foreground">{students.length ? 'Tidak ada siswa yang cocok.' : 'Belum ada siswa. Minta admin menambahkannya di menu Pengguna.'}</p>
			{/each}
		</div>
		<Pager total={matches.length} bind:page size={50} />
	</div>
</div>
