<script lang="ts">
	import Pager from '#lib/components/Pager.svelte';
	import StudentImport from '#lib/components/StudentImport.svelte';
	import { onMount } from 'svelte';
	import { authStore } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { apiError } from '#lib/utils.ts';
	import RoleGuard from '#lib/components/RoleGuard.svelte';
	import { Button } from '#lib/components/shadcn/ui/button/index.js';
	import LoginCards from '#lib/components/LoginCards.svelte';
	import Modal from '#lib/components/Modal.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import { IdCard, Pencil, Plus, Search, UserCheck, UserX } from 'lucide-svelte';
	import * as AlertDialog from '#lib/components/shadcn/ui/alert-dialog/index.ts';
	import { toast } from 'svelte-sonner';

	type UserItem = {
		id: string;
		email: string;
		name: string;
		role: string;
		class_name: string;
		is_active: boolean;
		created_by?: string;
	};

	let users = $state<UserItem[]>([]);
	let loading = $state(true);
	let listPage = $state(1);
	let search = $state('');
	let roleFilter = $state('');
	let classFilter = $state('');
	let classes = $derived([...new Set(users.filter((u) => u.role === 'student' && u.class_name).map((u) => u.class_name))].sort((a, b) => a.localeCompare(b, 'id', { numeric: true })));
	let shown = $derived(
		// Newest first, except inside one class, where people look for a name.
		(classFilter ? [...users].sort((a, b) => a.name.localeCompare(b.name, 'id', { numeric: true })) : users).filter((u) => (!roleFilter || u.role === roleFilter) && (!classFilter || u.class_name === classFilter) && `${u.name} ${u.email}`.toLowerCase().includes(search.trim().toLowerCase()))
	);
	// Cards are made for exactly the active students on screen.
	let cardStudents = $derived(shown.filter((u) => u.role === 'student' && u.is_active));
	let errorMsg = $state('');

	// Modal States
	let showCreateModal = $state(false);
	let showEditModal = $state(false);
	let deactivateDialogOpen = $state(false);

	// Form Data
	let formData = $state({
		id: '',
		email: '',
		name: '',
		password: '',
		class_name: '',
		role: 'student'
	});

	let userToDeactivate = $state<string | null>(null);
	let target = $derived(users.find((u) => u.id === userToDeactivate));
	const roleLabels: Record<string, string> = { student: 'Siswa', teacher: 'Guru', admin: 'Admin', super_admin: 'Super admin' };

	async function loadUsers() {
		loading = true;
		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/users'));
			if (!res.ok) throw new Error('Gagal memuat data pengguna');
			users = await res.json();
		} catch (e: any) {
			errorMsg = e.message;
			toast.error(errorMsg);
		} finally {
			loading = false;
		}
	}

	onMount(async () => {
		await loadUsers();
	});

	function openCreateForm() {
		formData = { id: '', email: '', name: '', password: '', class_name: classFilter, role: 'student' };
		showCreateModal = true;
	}

	function openEditForm(u: UserItem) {
		formData = { id: u.id, email: u.email, name: u.name, password: '', class_name: u.class_name, role: u.role };
		showEditModal = true;
	}

	async function submitForm() {
		try {
			const { id, password, ...fields } = formData;
			const res = await authStore.authFetch(getApiUrl(id ? `/api/v1/users/${id}` : '/api/v1/users'), {
				method: id ? 'PUT' : 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ ...fields, ...(password && { password }) })
			});
			if (!res.ok) throw await apiError(res, 'Pengguna gagal disimpan');
			toast.success(!id ? 'Pengguna ditambahkan' : password ? `Kata sandi ${fields.name} diganti` : 'Perubahan disimpan');
			showCreateModal = false;
			showEditModal = false;
			await loadUsers();
		} catch (e: any) {
			toast.error(e.message);
		}
	}

	let cardDialogOpen = $state(false);
	let cardProgress = $state<number | null>(null);
	let cards = $state.raw<any[]>([]);

	async function makeCards() {
		cardDialogOpen = false;
		const ids = cardStudents.map((u) => u.id);
		const made: any[] = [];
		try {
			// The server hashes every new password, so it takes 50 at a time.
			for (let i = 0; i < ids.length; i += 50) {
				cardProgress = i;
				const res = await authStore.authFetch(getApiUrl('/api/v1/users/cards'), { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ user_ids: ids.slice(i, i + 50) }) });
				if (!res.ok) throw await apiError(res, 'Kartu gagal dibuat');
				made.push(...(await res.json()));
			}
		} catch (e: any) {
			toast.error(made.length ? `${e.message}. ${made.length} kartu sudah jadi, cetak dulu yang ini.` : e.message);
		} finally {
			// Passwords already changed must be shown even when a later batch failed.
			cards = made;
			cardProgress = null;
		}
	}

	let renameOpen = $state(false);
	let newClass = $state('');

	async function renameClass() {
		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/users/class'), { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ from: classFilter, to: newClass }) });
			if (!res.ok) throw await apiError(res, 'Kelas gagal diubah');
			toast.success(`${(await res.json()).updated} siswa dipindah ke ${newClass.trim() || 'tanpa kelas'}`);
			renameOpen = false;
			classFilter = newClass.trim().replace(/\s+/g, ' ');
			await loadUsers();
		} catch (e: any) {
			toast.error(e.message);
		}
	}

	function promptDeactivate(id: string) {
		userToDeactivate = id;
		deactivateDialogOpen = true;
	}

	async function confirmDeactivate() {
		if (!userToDeactivate) return;
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/users/${userToDeactivate}/deactivate`), {
				method: 'PATCH'
			});
			if (!res.ok) {
				const data = await res.json();
				throw new Error(data.message || 'Gagal mengubah status pengguna');
			}
			toast.success('Status pengguna diubah');
			await loadUsers();
		} catch (e: any) {
			toast.error(e.message);
		} finally {
			deactivateDialogOpen = false;
		}
	}
</script>

<svelte:head>
	<title>Pengguna | cuyexam</title>
</svelte:head>

{#if cards.length}
	<LoginCards {cards} onBack={() => (cards = [])} />
{:else}
<div class="space-y-6">
	<PageHeader title="Pengguna" description="Akun siswa, guru, dan admin.">
		{#snippet actions()}<Button onclick={openCreateForm}><Plus /> Tambah pengguna</Button>{/snippet}
	</PageHeader>

	<StudentImport onDone={loadUsers} />

	<section class="overflow-hidden rounded-3xl border border-border bg-card shadow-sm" aria-label="Daftar pengguna">
		<div class="flex flex-wrap items-center gap-3 border-b border-border p-4">
			<div class="relative min-w-56 flex-1">
				<Search class="pointer-events-none absolute top-3.5 left-3.5 h-4 w-4 text-muted-foreground" />
				<input type="search" aria-label="Cari pengguna" bind:value={search} oninput={() => (listPage = 1)} placeholder="Cari nama, NIS, atau email" class="field pl-10" />
			</div>
			<select aria-label="Peran" bind:value={() => roleFilter, (v) => { roleFilter = v; listPage = 1; }} class="field w-auto">
				<option value="">Semua peran</option>
				{#each Object.entries(roleLabels) as [value, label]}<option {value}>{label}</option>{/each}
			</select>
			{#if classes.length}
				<select aria-label="Kelas" bind:value={() => classFilter, (v) => { classFilter = v; listPage = 1; }} class="field w-auto">
					<option value="">Semua kelas</option>
					{#each classes as name}<option value={name}>{name}</option>{/each}
				</select>
			{/if}
			{#if classFilter}<Button variant="outline" class="h-11" onclick={() => { newClass = classFilter; renameOpen = true; }}><Pencil /> Ganti nama kelas</Button>{/if}
			<Button variant="outline" class="h-11" disabled={!cardStudents.length || cardProgress !== null} onclick={() => (cardDialogOpen = true)}><IdCard /> {cardProgress !== null ? `Membuat ${cardProgress} dari ${cardStudents.length}` : 'Buat kartu login'}</Button>
		</div>
		<div class="relative overflow-x-auto">
			<table class="w-full min-w-[36rem] text-left text-sm">
				<thead class="border-b border-border text-xs text-muted-foreground">
					<tr>
						<th class="px-6 py-3 font-semibold">Nama</th>
						<th class="px-4 py-3 font-semibold">Kelas</th>
						<th class="px-4 py-3 font-semibold">Peran</th>
						<th class="px-4 py-3 font-semibold">Status</th>
						<th class="px-6 py-3"><span class="sr-only">Aksi</span></th>
					</tr>
				</thead>
				<tbody class="divide-y divide-border">
					{#each shown.slice((listPage - 1) * 25, listPage * 25) as u (u.id)}
						<tr class="transition-ui hover:bg-muted/40">
							<td class="px-6 py-3">
								<p class="font-semibold">{u.name}</p>
								<p class="text-xs text-muted-foreground">{u.email}</p>
							</td>
							<td class="px-4 py-3">{u.class_name || '-'}</td>
							<td class="px-4 py-3">{roleLabels[u.role] ?? u.role}</td>
							<td class="px-4 py-3">
								<span class="rounded-full px-2.5 py-1 text-xs font-semibold {u.is_active ? 'bg-emerald-500/12 text-emerald-600' : 'bg-muted text-muted-foreground'}">{u.is_active ? 'Aktif' : 'Nonaktif'}</span>
							</td>
							<td class="px-6 py-3">
								<div class="flex justify-end gap-1">
									<RoleGuard targetRole={u.role}>
										<Button variant="ghost" size="icon" aria-label="Ubah {u.name}" title="Ubah" onclick={() => openEditForm(u)}><Pencil /></Button>
										<Button variant="ghost" size="icon" aria-label="{u.is_active ? 'Nonaktifkan' : 'Aktifkan'} {u.name}" title={u.is_active ? 'Nonaktifkan' : 'Aktifkan'} onclick={() => promptDeactivate(u.id)}>
											{#if u.is_active}<UserX />{:else}<UserCheck />{/if}
										</Button>
									</RoleGuard>
								</div>
							</td>
						</tr>
					{:else}
						<tr><td colspan="5" class="px-6 py-14 text-center text-muted-foreground">{loading ? 'Memuat pengguna...' : users.length ? 'Tidak ada pengguna yang cocok.' : 'Belum ada pengguna.'}</td></tr>
					{/each}
				</tbody>
			</table>
		</div>
		<Pager total={shown.length} bind:page={listPage} />
	</section>
</div>
{/if}

<Modal bind:open={() => showCreateModal || showEditModal, (v) => { if (!v) showCreateModal = showEditModal = false; }} title={showCreateModal ? 'Tambah pengguna' : 'Ubah pengguna'}>
	<form id="user-form" class="space-y-4" onsubmit={(e) => { e.preventDefault(); submitForm(); }}>
		<div>
			<label for="name" class="mb-1.5 block text-sm font-semibold">Nama lengkap</label>
			<input id="name" type="text" bind:value={formData.name} required class="field" placeholder="Budi Santoso" />
		</div>
		<div>
			<label for="email" class="mb-1.5 block text-sm font-semibold">{formData.role === 'student' ? 'NIS atau email' : 'Email atau nama pengguna'}</label>
			<input id="email" type="text" autocapitalize="none" spellcheck="false" bind:value={formData.email} required class="field" placeholder={formData.role === 'student' ? '20260001' : 'budi@sekolah.sch.id'} />
			<p class="mt-1.5 text-xs text-muted-foreground">Dipakai untuk masuk.</p>
		</div>
		{#if formData.role === 'student'}
			<div>
				<label for="class" class="mb-1.5 block text-sm font-semibold">Kelas</label>
				<input id="class" type="text" list="class-names" maxlength="40" bind:value={formData.class_name} class="field" placeholder="7A" />
				<datalist id="class-names">{#each classes as name}<option value={name}></option>{/each}</datalist>
			</div>
		{/if}
		<div>
			<label for="password" class="mb-1.5 block text-sm font-semibold">{showCreateModal ? 'Kata sandi awal' : 'Kata sandi baru'}</label>
			<input id="password" type="text" autocomplete="off" autocapitalize="none" spellcheck="false" minlength="8" maxlength="72" bind:value={formData.password} required={showCreateModal} class="field font-mono" />
			<p class="mt-1.5 text-xs text-muted-foreground">{showCreateModal ? 'Minimal 8 karakter.' : 'Kosongkan bila tidak diganti. Bila diisi, pengguna ini keluar dari semua perangkat.'}</p>
		</div>
		<div>
			<label for="role" class="mb-1.5 block text-sm font-semibold">Peran</label>
			<select id="role" bind:value={formData.role} class="field">
				<option value="student">Siswa</option>
				<option value="teacher">Guru</option>
				{#if authStore.user?.role === 'super_admin'}
					<option value="admin">Admin</option>
					<option value="super_admin">Super admin</option>
				{/if}
			</select>
			{#if authStore.user?.role === 'admin'}<p class="mt-1.5 text-xs text-muted-foreground">Admin hanya bisa membuat akun guru dan siswa.</p>{/if}
		</div>
	</form>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (showCreateModal = showEditModal = false)}>Batal</Button>
		<Button type="submit" form="user-form">Simpan</Button>
	{/snippet}
</Modal>

<AlertDialog.Root bind:open={deactivateDialogOpen}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>{target?.is_active ? 'Nonaktifkan' : 'Aktifkan'} {target?.name ?? 'pengguna'}?</AlertDialog.Title>
			<AlertDialog.Description>{target?.is_active ? 'Pengguna ini tidak bisa masuk sampai diaktifkan lagi.' : 'Pengguna ini bisa masuk kembali dengan kata sandi lamanya.'}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Batal</AlertDialog.Cancel>
			<AlertDialog.Action onclick={confirmDeactivate}>{target?.is_active ? 'Nonaktifkan' : 'Aktifkan'}</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root bind:open={cardDialogOpen}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Buat kartu login untuk {cardStudents.length} siswa{classFilter ? ` kelas ${classFilter}` : ''}?</AlertDialog.Title>
			<AlertDialog.Description>Setiap siswa mendapat kata sandi baru yang dicetak di kartunya. Kata sandi lama tidak berlaku lagi, dan siswa yang sedang masuk akan dikeluarkan. Jangan lakukan ini saat ujian berlangsung.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Batal</AlertDialog.Cancel>
			<AlertDialog.Action onclick={makeCards}>Buat kartu</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

<Modal bind:open={renameOpen} title="Ganti nama kelas {classFilter}" description="Berlaku untuk semua siswa di kelas ini. Berguna saat kenaikan kelas.">
	<form id="class-form" onsubmit={(e) => { e.preventDefault(); renameClass(); }}>
		<label for="new-class" class="mb-1.5 block text-sm font-semibold">Nama baru</label>
		<input id="new-class" type="text" maxlength="40" bind:value={newClass} class="field" />
		<p class="mt-1.5 text-xs text-muted-foreground">Kosongkan untuk mengeluarkan semua siswa dari kelas ini. Bila nama barunya sudah ada, kedua kelas digabung: ubah kelas tertinggi lebih dulu.</p>
	</form>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (renameOpen = false)}>Batal</Button>
		<Button type="submit" form="class-form">Simpan</Button>
	{/snippet}
</Modal>
