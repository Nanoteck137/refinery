<script lang="ts">
	import { invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError } from "$lib";
	import { Button, Input, Label } from "$lib/components/ui";
	import Spinner from "$lib/components/Spinner.svelte";
	import SectionHeader from "$lib/components/SectionHeader.svelte";
	import { KeyRound, Plus, Settings, ShieldCheck, User } from "@lucide/svelte";
	import { untrack } from "svelte";
	import { toast } from "svelte-sonner";

	import ApiToken from "./ApiToken.svelte";
	import ChangeDisplayName from "./ChangeDisplayName.svelte";
	import NewApiTokenModal from "./NewApiTokenModal.svelte";
	import QuickCode from "./QuickCode.svelte";

	let { data } = $props();

	const apiClient = getApiClient();

	let openNewApiTokenModal = $state(false);
	let pictureUrl = $state(untrack(() => data.userData.picture ?? ""));
	let savingPicture = $state(false);

	async function savePicture() {
		savingPicture = true;

		const res = await apiClient.updateMe({
			pictureUrl: pictureUrl.trim(),
		});
		if (!res.success) {
			savingPicture = false;
			return handleApiError(res.error);
		}

		toast.success("Profile picture updated");
		savingPicture = false;
		invalidateAll();
	}
</script>

<div class="flex flex-col gap-8">
	<SectionHeader>
		<Settings />
		Settings
	</SectionHeader>

	<section class="flex flex-col gap-4">
		<SectionHeader>
			<User />
			Profile
		</SectionHeader>

		<div class="flex flex-col gap-6 rounded-lg border p-4">
			<ChangeDisplayName currentName={data.userData.displayName} />

			<div class="flex flex-col gap-2 border-t pt-4">
				<Label for="pictureUrl">Profile picture URL</Label>
				<div class="flex flex-col gap-2 sm:flex-row">
					<Input
						id="pictureUrl"
						type="url"
						placeholder="https://example.com/avatar.png"
						class="max-w-sm"
						bind:value={pictureUrl}
					/>

					<Button
						variant="outline"
						onclick={savePicture}
						disabled={savingPicture}
					>
						Save
						{#if savingPicture}
							<Spinner />
						{/if}
					</Button>
				</div>
			</div>
		</div>
	</section>

	<section class="flex flex-col gap-4">
		<SectionHeader>
			<ShieldCheck />
			Security
		</SectionHeader>

		<div class="rounded-lg border p-4">
			<QuickCode />
		</div>
	</section>

	<section class="flex flex-col gap-4">
		<SectionHeader count={data.tokens.length}>
			<KeyRound />
			API Tokens
			{#snippet actions()}
				<Button
					size="sm"
					variant="outline"
					onclick={() => {
						openNewApiTokenModal = true;
					}}
				>
					<Plus size={14} />
					New Token
				</Button>
			{/snippet}
		</SectionHeader>

		{#if data.tokens.length === 0}
			<div class="flex flex-col items-center gap-2 rounded-lg border py-16">
				<KeyRound size={32} class="text-muted-foreground/40" />
				<p class="text-sm text-muted-foreground">
					No API tokens yet. Create one to access refinery programmatically.
				</p>
			</div>
		{:else}
			<div class="flex flex-col divide-y rounded-lg border px-4">
				{#each data.tokens as token (token.id)}
					<ApiToken {token} />
				{/each}
			</div>
		{/if}
	</section>
</div>

<NewApiTokenModal bind:open={openNewApiTokenModal} />
