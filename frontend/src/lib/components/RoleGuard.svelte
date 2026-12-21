<script lang="ts">
	import { authStore } from '#lib';

	let { targetRole, children }: { targetRole: string; children: import('svelte').Snippet } = $props();

	let canManage = $derived.by(() => {
		const actorRole = authStore.user?.role;
		if (actorRole === 'super_admin') return true;
		if (actorRole === 'admin') {
			return targetRole === 'teacher' || targetRole === 'student';
		}
		return false;
	});
</script>

{#if canManage}
	{@render children()}
{/if}
