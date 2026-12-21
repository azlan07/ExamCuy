<script lang="ts">
	import Pager from '#lib/components/Pager.svelte';
	import StudentImport from '#lib/components/StudentImport.svelte';
	import { onMount } from 'svelte';
	import { authStore } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import RoleGuard from '#lib/components/RoleGuard.svelte';
	import { 
		Users, 
		Plus, 
		Edit2, 
		Trash2, 
		ShieldCheck, 
		UserX, 
		UserCheck,
		Search,
		ShieldAlert
	} from 'lucide-svelte';
	import * as AlertDialog from '#lib/components/shadcn/ui/alert-dialog/index.ts';
	import { toast } from 'svelte-sonner';

	type UserItem = {
		id: string;
		email: string;
		name: string;
		role: string;
		is_active: boolean;
		created_by?: string;
	};

	let users = $state<UserItem[]>([]);
	let loading = $state(true);
	let listPage = $state(1);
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
		role: 'student'
	});

	let userToDeactivate = $state<string | null>(null);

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
		formData = { id: '', email: '', name: '', password: '', role: 'student' };
		showCreateModal = true;
	}

	function openEditForm(u: UserItem) {
		formData = { id: u.id, email: u.email, name: u.name, password: '', role: u.role };
		showEditModal = true;
	}

	async function submitForm() {
		try {
			if (showCreateModal) {
				const res = await authStore.authFetch(getApiUrl('/api/v1/users'), {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({
						email: formData.email,
						name: formData.name,
						password: formData.password,
						role: formData.role
					})
				});
				if (!res.ok) {
					const data = await res.json();
					throw new Error(data.message || 'Gagal membuat pengguna');
				}
				toast.success('Pengguna berhasil dibuat');
			} else {
				const res = await authStore.authFetch(getApiUrl(`/api/v1/users/${formData.id}`), {
					method: 'PUT',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({
						email: formData.email,
						name: formData.name,
						role: formData.role
					})
				});
				if (!res.ok) {
					const data = await res.json();
					throw new Error(data.message || 'Gagal mengubah pengguna');
				}
				toast.success('Pengguna berhasil diperbarui');
			}
			showCreateModal = false;
			showEditModal = false;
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
			toast.success('Status pengguna berhasil diubah');
			await loadUsers();
		} catch (e: any) {
			toast.error(e.message);
		} finally {
			deactivateDialogOpen = false;
			userToDeactivate = null;
		}
	}
</script>

<div class="max-w-7xl mx-auto space-y-6">
	<!-- Header Section -->
	<div class="flex flex-col md:flex-row md:items-end justify-between gap-4">
		<div class="space-y-1.5">
			<h1 class="text-3xl font-bold tracking-tight text-foreground flex items-center">
				<Users class="mr-3 h-8 w-8 text-primary" />
				Manajemen Pengguna
			</h1>
			<p class="text-sm text-muted-foreground max-w-2xl">
				Kelola akses dan hierarki pengguna aplikasi.
			</p>
		</div>
		<div class="flex gap-3">
			<button 
				onclick={openCreateForm}
				class="flex items-center px-4 py-2 bg-primary text-primary-foreground hover:bg-primary/90 rounded-xl font-semibold text-sm transition-all shadow-sm">
				<Plus class="h-4 w-4 mr-2" />
				Tambah Pengguna
			</button>
		</div>
	</div>

	<StudentImport onDone={loadUsers} />

	<!-- Table Section -->
	<div class="bg-card border border-border rounded-2xl shadow-sm overflow-hidden">
		<div class="overflow-x-auto">
			<table class="w-full text-sm text-left">
				<thead class="text-xs text-muted-foreground uppercase bg-muted/30 border-b border-border">
					<tr>
						<th class="px-6 py-4 font-bold tracking-wider">Nama & Email</th>
						<th class="px-6 py-4 font-bold tracking-wider">Role</th>
						<th class="px-6 py-4 font-bold tracking-wider">Status</th>
						<th class="px-6 py-4 font-bold tracking-wider text-right">Aksi</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-border">
					{#if loading}
						<tr>
							<td colspan="4" class="px-6 py-8 text-center text-muted-foreground">Memuat data...</td>
						</tr>
					{:else if users.length === 0}
						<tr>
							<td colspan="4" class="px-6 py-8 text-center text-muted-foreground">Belum ada pengguna.</td>
						</tr>
					{:else}
						{#each users.slice((listPage - 1) * 25, listPage * 25) as u (u.id)}
							<tr class="hover:bg-muted/10 transition-colors group">
								<td class="px-6 py-4">
									<div class="font-bold text-foreground">{u.name}</div>
									<div class="text-xs text-muted-foreground">{u.email}</div>
								</td>
								<td class="px-6 py-4">
									<span class="px-2.5 py-1 rounded-full text-xs font-bold uppercase tracking-wider border
										{u.role === 'super_admin' ? 'bg-purple-500/10 text-purple-600 border-purple-500/20' : 
										u.role === 'admin' ? 'bg-indigo-500/10 text-indigo-600 border-indigo-500/20' : 
										u.role === 'teacher' ? 'bg-emerald-500/10 text-emerald-600 border-emerald-500/20' : 
										'bg-blue-500/10 text-blue-600 border-blue-500/20'}">
										{u.role.replace('_', ' ')}
									</span>
								</td>
								<td class="px-6 py-4">
									{#if u.is_active}
										<span class="flex items-center text-emerald-600 text-xs font-bold">
											<UserCheck class="w-3.5 h-3.5 mr-1" /> Aktif
										</span>
									{:else}
										<span class="flex items-center text-rose-500 text-xs font-bold">
											<UserX class="w-3.5 h-3.5 mr-1" /> Nonaktif
										</span>
									{/if}
								</td>
								<td class="px-6 py-4 text-right space-x-2">
									<!-- RoleGuard to protect Edit and Deactivate buttons -->
									<RoleGuard targetRole={u.role}>
										<button 
											onclick={() => openEditForm(u)}
											class="p-2 text-muted-foreground hover:text-primary hover:bg-primary/10 rounded-lg transition-colors inline-block"
											title="Edit Pengguna">
											<Edit2 class="w-4 h-4" />
										</button>
										<button 
											onclick={() => promptDeactivate(u.id)}
											class="p-2 text-muted-foreground hover:text-rose-500 hover:bg-rose-500/10 rounded-lg transition-colors inline-block"
											title="Toggle Status Aktif">
											{#if u.is_active}
												<UserX class="w-4 h-4" />
											{:else}
												<UserCheck class="w-4 h-4" />
											{/if}
										</button>
									</RoleGuard>
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>
			</table>
		</div>
		<Pager total={users.length} bind:page={listPage} />
	</div>
</div>

<!-- Modal Form Create/Edit -->
{#if showCreateModal || showEditModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4">
		<div class="bg-card rounded-2xl max-w-lg w-full shadow-2xl overflow-hidden border border-border flex flex-col max-h-[90vh]">
			<div class="p-5 border-b border-border bg-muted/10 flex justify-between items-center shrink-0">
				<h2 class="text-xl font-bold flex items-center gap-2">
					{#if showCreateModal}
						<Plus class="w-5 h-5 text-primary" /> Tambah Pengguna Baru
					{:else}
						<Edit2 class="w-5 h-5 text-primary" /> Edit Pengguna
					{/if}
				</h2>
			</div>

			<div class="p-6 overflow-y-auto space-y-4">
				<div class="space-y-1.5">
					<label for="name" class="block text-xs font-bold uppercase tracking-wider text-muted-foreground">Nama Lengkap</label>
					<input id="name" type="text" bind:value={formData.name} class="w-full px-3 py-2 rounded-lg border border-input bg-background focus:outline-none focus:ring-2 focus:ring-primary/50" placeholder="Contoh: Budi Santoso" />
				</div>

				<div class="space-y-1.5">
					<label for="email" class="block text-xs font-bold uppercase tracking-wider text-muted-foreground">Email</label>
					<input id="email" type="email" bind:value={formData.email} class="w-full px-3 py-2 rounded-lg border border-input bg-background focus:outline-none focus:ring-2 focus:ring-primary/50" placeholder="budi@school.id" />
				</div>

				{#if showCreateModal}
					<div class="space-y-1.5">
						<label for="password" class="block text-xs font-bold uppercase tracking-wider text-muted-foreground">Password Awal</label>
						<input id="password" type="password" bind:value={formData.password} class="w-full px-3 py-2 rounded-lg border border-input bg-background focus:outline-none focus:ring-2 focus:ring-primary/50" placeholder="Masukkan password" />
					</div>
				{/if}

				<div class="space-y-1.5">
					<label for="role" class="block text-xs font-bold uppercase tracking-wider text-muted-foreground">Role</label>
					<select id="role" bind:value={formData.role} class="w-full px-3 py-2 rounded-lg border border-input bg-background focus:outline-none focus:ring-2 focus:ring-primary/50">
						{#if authStore.user?.role === 'super_admin'}
							<option value="super_admin">Super Admin</option>
							<option value="admin">Admin</option>
						{/if}
						<option value="teacher">Teacher (Guru)</option>
						<option value="student">Student (Siswa)</option>
					</select>
					{#if authStore.user?.role === 'admin'}
						<p class="text-xs text-muted-foreground mt-1 flex items-center">
							<ShieldAlert class="w-3 h-3 mr-1" />
							Sebagai Admin, Anda hanya dapat membuat/mengedit Teacher dan Student.
						</p>
					{/if}
				</div>
			</div>

			<div class="p-5 border-t border-border bg-muted/10 flex justify-end gap-3 shrink-0">
				<button 
					onclick={() => { showCreateModal = false; showEditModal = false; }}
					class="px-5 py-2.5 rounded-xl font-semibold text-sm border border-input hover:bg-muted transition-all">
					Batal
				</button>
				<button 
					onclick={submitForm}
					class="px-5 py-2.5 rounded-xl font-semibold text-sm bg-primary text-primary-foreground hover:bg-primary/90 transition-all shadow-sm">
					Simpan
				</button>
			</div>
		</div>
	</div>
{/if}

<!-- Deactivate Confirmation Dialog -->
<AlertDialog.Root bind:open={deactivateDialogOpen}>
	<AlertDialog.Content class="rounded-2xl border border-border shadow-2xl">
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl font-bold flex items-center text-rose-500">
				<ShieldAlert class="w-5 h-5 mr-2" /> Konfirmasi Perubahan Status
			</AlertDialog.Title>
			<AlertDialog.Description class="text-sm text-muted-foreground mt-2">
				Apakah Anda yakin ingin mengubah status aktif/nonaktif dari pengguna ini? Pengguna yang dinonaktifkan tidak akan bisa login ke dalam sistem.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer class="mt-6 flex justify-end gap-3">
			<AlertDialog.Cancel class="px-5 py-2.5 rounded-xl font-semibold text-sm border-none bg-muted/50 hover:bg-muted transition-all text-foreground">Batal</AlertDialog.Cancel>
			<AlertDialog.Action 
				onclick={confirmDeactivate}
				class="px-5 py-2.5 rounded-xl font-semibold text-sm bg-rose-500 text-white hover:bg-rose-600 transition-all shadow-sm">
				Ya, Lanjutkan
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
