<script lang="ts">
	import { invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError } from "$lib";
	import type { WebhookTargetData } from "$lib/api/types";
	import { Badge, Button } from "$lib/components/ui";
	import WebhookTargetDialog from "$lib/components/WebhookTargetDialog.svelte";
	import SectionHeader from "$lib/components/SectionHeader.svelte";
	import Spacer from "$lib/components/Spacer.svelte";
	import { Pencil, Plus, Send, Trash2, Webhook } from "@lucide/svelte";
	import { toast } from "svelte-sonner";

	let { data } = $props();

	const apiClient = getApiClient();

	let dialogOpen = $state(false);
	let editing = $state<WebhookTargetData | null>(null);
	let testingId = $state("");

	async function testTarget(target: WebhookTargetData) {
		testingId = target.id;

		const res = await apiClient.testWebhookTarget(target.id);

		testingId = "";

		if (!res.success) {
			return handleApiError(res.error);
		}

		if (!res.data.ok) {
			toast.error("Webhook test failed", {
				description: res.data.message,
			});
			return;
		}

		toast.success("Webhook connected", {
			description: res.data.message,
		});
	}

	function createTarget() {
		editing = null;
		dialogOpen = true;
	}

	function editTarget(target: WebhookTargetData) {
		editing = target;
		dialogOpen = true;
	}

	async function deleteTarget(target: WebhookTargetData) {
		if (
			!confirm(
				`Delete webhook target "${target.name}"? Projects still using it must be reassigned first.`,
			)
		) {
			return;
		}

		const res = await apiClient.deleteWebhookTarget(target.id);
		if (!res.success) {
			return handleApiError(res.error);
		}

		toast.success("Webhook target deleted");
		await invalidateAll();
	}
</script>

<section>
	<SectionHeader count={data.targets.length}>
		<Webhook />
		Webhook Targets
		{#snippet actions()}
			<Button size="sm" variant="outline" onclick={createTarget}>
				<Plus size={14} />
				New Target
			</Button>
		{/snippet}
	</SectionHeader>

	<Spacer />

	{#if data.targets.length === 0}
		<div
			class="flex flex-col items-center gap-4 rounded-lg border border-dashed p-8 text-center"
		>
			<Webhook class="size-8 text-muted-foreground/50" />
			<div class="flex max-w-lg flex-col gap-1">
				<h2 class="text-lg font-semibold">No webhook targets configured</h2>
				<p class="text-sm text-muted-foreground">
					Add a Drydock image webhook endpoint, then select it on a project.
				</p>
			</div>
			<Button onclick={createTarget}>
				<Plus />
				Add target
			</Button>
		</div>
	{:else}
		<div class="flex flex-col divide-y rounded-lg border bg-card">
			{#each data.targets as target (target.id)}
				<div class="flex flex-wrap items-center justify-between gap-3 p-4">
					<div class="flex min-w-0 flex-col gap-1">
						<div class="flex flex-wrap items-center gap-2">
							<span class="font-medium">{target.name}</span>
							{#if target.enabled}
								<Badge variant="secondary">Enabled</Badge>
							{:else}
								<Badge variant="outline">Disabled</Badge>
							{/if}
							{#if target.hasSecret}
								<Badge variant="outline">Secret set</Badge>
							{/if}
						</div>
						<span class="truncate font-mono text-xs text-muted-foreground">
							{target.url}
						</span>
					</div>

					<div class="flex shrink-0 items-center gap-1">
						<Button
							variant="ghost"
							size="icon"
							title="Test webhook"
							disabled={testingId === target.id}
							onclick={() => testTarget(target)}
						>
							<Send
								size={16}
								class={testingId === target.id ? "animate-pulse" : ""}
							/>
						</Button>
						<Button
							variant="ghost"
							size="icon"
							title="Edit webhook target"
							onclick={() => editTarget(target)}
						>
							<Pencil size={16} />
						</Button>
						<Button
							variant="ghost"
							size="icon"
							class="text-destructive hover:text-destructive"
							title="Delete webhook target"
							onclick={() => deleteTarget(target)}
						>
							<Trash2 size={16} />
						</Button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</section>

<WebhookTargetDialog bind:open={dialogOpen} target={editing} />
