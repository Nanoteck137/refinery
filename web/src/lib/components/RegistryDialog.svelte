<script lang="ts">
	import { invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError } from "$lib";
	import type { RegistryData, UpdateRegistryBody } from "$lib/api/types";
	import { Button, Dialog, Input, Label } from "$lib/components/ui";
	import FormItem from "$lib/components/FormItem.svelte";
	import Spinner from "$lib/components/Spinner.svelte";
	import { Database } from "@lucide/svelte";
	import { untrack } from "svelte";
	import { toast } from "svelte-sonner";

	export type Props = {
		open: boolean;
		registry?: RegistryData | null;
	};

	let { open = $bindable(), registry = null }: Props = $props();

	const apiClient = getApiClient();

	let name = $state("");
	let basePath = $state("");
	let username = $state("");
	let password = $state("");
	let clearPassword = $state(false);
	let saving = $state(false);

	$effect(() => {
		if (!open) {
			return;
		}

		const current = untrack(() => registry);

		name = current?.name ?? "";
		basePath = current?.basePath ?? "";
		username = current?.username ?? "";
		password = "";
		clearPassword = false;
		saving = false;
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();

		saving = true;

		let res;

		if (registry) {
			const body: UpdateRegistryBody = {
				name,
				basePath,
				username,
				clearPassword,
			};

			if (password) {
				body.password = password;
			}

			res = await apiClient.updateRegistry(registry.id, body);
		} else {
			res = await apiClient.createRegistry({
				name,
				basePath,
				username,
				password,
			});
		}

		saving = false;

		if (!res.success) {
			return handleApiError(res.error);
		}

		open = false;
		toast.success(registry ? "Registry saved" : "Registry created");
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
					<Database size={18} class="text-white" />
				</div>
				<div>
					<Dialog.Title>
						{registry ? "Edit Registry" : "New Registry"}
					</Dialog.Title>
					<Dialog.Description>
						Credentials and base path used for image pushes.
					</Dialog.Description>
				</div>
			</div>
		</Dialog.Header>

		<form class="flex flex-col gap-4" onsubmit={submit}>
			<FormItem>
				<Label for="registry-name">Name</Label>
				<Input
					id="registry-name"
					bind:value={name}
					placeholder="nanoteck137"
				/>
			</FormItem>

			<FormItem>
				<Label for="registry-base-path">Base path</Label>
				<Input
					id="registry-base-path"
					bind:value={basePath}
					placeholder="forgejo.nanoteck137.net/nanoteck137"
				/>
				<p class="text-xs text-muted-foreground">
					Host and namespace without a scheme. Project images are appended to
					this.
				</p>
			</FormItem>

			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
				<FormItem>
					<Label for="registry-username">Username</Label>
					<Input id="registry-username" bind:value={username} />
				</FormItem>

				<FormItem>
					<Label for="registry-password">Password</Label>
					<Input
						id="registry-password"
						type="password"
						bind:value={password}
						disabled={clearPassword}
						placeholder={registry?.hasPassword
							? "Leave blank to keep current"
							: ""}
					/>
				</FormItem>
			</div>

			{#if registry?.hasPassword}
				<label class="flex items-center gap-2 text-sm">
					<input type="checkbox" bind:checked={clearPassword} class="size-4" />
					Clear stored password
				</label>
			{/if}

			<Dialog.Footer>
				<Button type="button" variant="outline" onclick={() => (open = false)}>
					Cancel
				</Button>
				<Button type="submit" disabled={saving}>
					{registry ? "Save" : "Create registry"}
					{#if saving}
						<Spinner class="h-4 w-4" />
					{/if}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
