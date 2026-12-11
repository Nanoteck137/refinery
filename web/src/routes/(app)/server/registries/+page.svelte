<script lang="ts">
	import { invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError } from "$lib";
	import type { RegistryData } from "$lib/api/types";
	import { Badge, Button } from "$lib/components/ui";
	import RegistryDialog from "$lib/components/RegistryDialog.svelte";
	import SectionHeader from "$lib/components/SectionHeader.svelte";
	import Spacer from "$lib/components/Spacer.svelte";
	import { Database, Pencil, Plus, Trash2 } from "@lucide/svelte";
	import { toast } from "svelte-sonner";

	let { data } = $props();

	const apiClient = getApiClient();

	let dialogOpen = $state(false);
	let editing = $state<RegistryData | null>(null);

	function createRegistry() {
		editing = null;
		dialogOpen = true;
	}

	function editRegistry(registry: RegistryData) {
		editing = registry;
		dialogOpen = true;
	}

	async function deleteRegistry(registry: RegistryData) {
		if (
			!confirm(
				`Delete registry "${registry.name}"? Projects still using it must be reassigned first.`,
			)
		) {
			return;
		}

		const res = await apiClient.deleteRegistry(registry.id);
		if (!res.success) {
			return handleApiError(res.error);
		}

		toast.success("Registry deleted");
		await invalidateAll();
	}
</script>

<section>
	<SectionHeader count={data.registries.length}>
		<Database />
		Registries
		{#snippet actions()}
			<Button size="sm" variant="outline" onclick={createRegistry}>
				<Plus size={14} />
				New Registry
			</Button>
		{/snippet}
	</SectionHeader>

	<Spacer />

	{#if data.registries.length === 0}
		<div
			class="flex flex-col items-center gap-4 rounded-lg border border-dashed p-8 text-center"
		>
			<Database class="size-8 text-muted-foreground/50" />
			<div class="flex max-w-lg flex-col gap-1">
				<h2 class="text-lg font-semibold">No registries configured</h2>
				<p class="text-sm text-muted-foreground">
					Add a registry base path and credentials, then select it on a project.
				</p>
			</div>
			<Button onclick={createRegistry}>
				<Plus />
				Add registry
			</Button>
		</div>
	{:else}
		<div class="flex flex-col divide-y rounded-lg border bg-card">
			{#each data.registries as registry (registry.id)}
				<div class="flex flex-wrap items-center justify-between gap-3 p-4">
					<div class="flex min-w-0 flex-col gap-1">
						<div class="flex flex-wrap items-center gap-2">
							<span class="font-medium">{registry.name}</span>
							{#if registry.hasPassword}
								<Badge variant="secondary">Password set</Badge>
							{:else}
								<Badge variant="outline">No password</Badge>
							{/if}
						</div>
						<span class="font-mono text-xs text-muted-foreground">
							{registry.basePath}
						</span>
						<span class="text-xs text-muted-foreground">
							Username: {registry.username || "—"}
						</span>
					</div>

					<div class="flex shrink-0 items-center gap-1">
						<Button
							variant="ghost"
							size="icon"
							title="Edit registry"
							onclick={() => editRegistry(registry)}
						>
							<Pencil size={16} />
						</Button>
						<Button
							variant="ghost"
							size="icon"
							class="text-destructive hover:text-destructive"
							title="Delete registry"
							onclick={() => deleteRegistry(registry)}
						>
							<Trash2 size={16} />
						</Button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</section>

<RegistryDialog bind:open={dialogOpen} registry={editing} />
