<script lang="ts">
	import { invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError } from "$lib";
	import type {
		UpdateWebhookTargetBody,
		WebhookTargetData,
	} from "$lib/api/types";
	import { Button, Checkbox, Dialog, Input, Label } from "$lib/components/ui";
	import FormItem from "$lib/components/FormItem.svelte";
	import { Webhook } from "@lucide/svelte";
	import { untrack } from "svelte";
	import { toast } from "svelte-sonner";

	export type Props = {
		open: boolean;
		target?: WebhookTargetData | null;
	};

	let { open = $bindable(), target = null }: Props = $props();

	const apiClient = getApiClient();

	let name = $state("");
	let url = $state("");
	let secret = $state("");
	let enabled = $state(true);
	let saving = $state(false);

	$effect(() => {
		if (!open) {
			return;
		}

		const current = untrack(() => target);

		name = current?.name ?? "";
		url = current?.url ?? "";
		secret = "";
		enabled = current?.enabled ?? true;
		saving = false;
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();

		saving = true;

		let res;

		if (target) {
			const body: UpdateWebhookTargetBody = {
				name,
				url,
				enabled,
			};

			if (secret) {
				body.secret = secret;
			}

			res = await apiClient.updateWebhookTarget(target.id, body);
		} else {
			res = await apiClient.createWebhookTarget({
				name,
				url,
				secret,
			});
		}

		saving = false;

		if (!res.success) {
			return handleApiError(res.error);
		}

		open = false;
		toast.success(target ? "Webhook target saved" : "Webhook target created");
		await invalidateAll();
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<div class="flex items-center gap-3">
				<div
					class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-linear-to-tr from-logo-1 via-logo-2 to-logo-3"
				>
					<Webhook size={18} class="text-white" />
				</div>
				<div>
					<Dialog.Title>
						{target ? "Edit Webhook Target" : "New Webhook Target"}
					</Dialog.Title>
					<Dialog.Description>
						Drydock image update endpoint and signing secret.
					</Dialog.Description>
				</div>
			</div>
		</Dialog.Header>

		<form class="flex flex-col gap-4" onsubmit={submit}>
			<FormItem>
				<Label for="webhook-target-name">Name</Label>
				<Input
					id="webhook-target-name"
					bind:value={name}
					placeholder="Shipyard Drydock"
				/>
			</FormItem>

			<FormItem>
				<Label for="webhook-target-url">URL</Label>
				<Input
					id="webhook-target-url"
					bind:value={url}
					placeholder="https://drydock.example.com/api/v1/webhooks/image"
				/>
			</FormItem>

			<FormItem>
				<Label for="webhook-target-secret">Secret</Label>
				<Input
					id="webhook-target-secret"
					type="password"
					bind:value={secret}
					placeholder={target?.hasSecret
						? "Leave blank to keep current secret"
						: "Shared HMAC secret"}
				/>
				{#if target?.hasSecret}
					<p class="text-xs text-muted-foreground">
						A secret is already configured.
					</p>
				{/if}
			</FormItem>

			<Label class="flex items-center gap-2 text-sm font-normal">
				<Checkbox bind:checked={enabled} />
				Enabled
			</Label>

			<div class="flex justify-end gap-2 pt-2">
				<Button type="button" variant="outline" onclick={() => (open = false)}>
					Cancel
				</Button>
				<Button type="submit" disabled={saving}>
					{saving ? "Saving..." : "Save"}
				</Button>
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>
