<script lang="ts">
	import { AtSign, Calendar, ShieldCheck, User } from "@lucide/svelte";
	import SectionHeader from "$lib/components/SectionHeader.svelte";
	import Spacer from "$lib/components/Spacer.svelte";

	let { data } = $props();

	let roleLabel = $derived(
		(
			{
				super_user: "Super User",
				admin: "Admin",
				user: "User",
			} as Record<string, string>
		)[data.userData.role] ?? data.userData.role,
	);

	let memberSince = $derived(
		new Date(data.userData.created).toLocaleDateString(undefined, {
			year: "numeric",
			month: "long",
			day: "numeric",
		}),
	);
</script>

<div class="flex flex-col gap-4">
	<SectionHeader>
		<User />
		Account
	</SectionHeader>

	<Spacer />

	<div class="rounded-lg border bg-card p-4">
		<div class="flex flex-col divide-y">
			<div class="flex items-center justify-between gap-4 py-3">
				<span class="flex items-center gap-2 text-sm text-muted-foreground">
					<AtSign size={16} />
					Email
				</span>
				<span class="text-sm font-medium">{data.userData.email}</span>
			</div>
			<div class="flex items-center justify-between gap-4 py-3">
				<span class="flex items-center gap-2 text-sm text-muted-foreground">
					<ShieldCheck size={16} />
					Role
				</span>
				<span class="text-sm font-medium">{roleLabel}</span>
			</div>
			<div class="flex items-center justify-between gap-4 py-3">
				<span class="flex items-center gap-2 text-sm text-muted-foreground">
					<Calendar size={16} />
					Member since
				</span>
				<span class="text-sm font-medium">{memberSince}</span>
			</div>
		</div>
	</div>
</div>
