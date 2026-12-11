<script lang="ts">
	import { getApiClient, handleApiError } from "$lib";
	import { Button, Input, Label } from "$lib/components/ui";
	import { QrCode } from "@lucide/svelte";
	import { toast } from "svelte-sonner";

	const apiClient = getApiClient();

	let code = $state("");
	let submitting = $state(false);

	async function claimCode(e: SubmitEvent) {
		e.preventDefault();

		submitting = true;

		const res = await apiClient.authClaimQuickConnectCode({ code });
		submitting = false;

		if (!res.success) {
			if (res.error.type === "REQUEST_NOT_FOUND") {
				toast.error("Invalid or expired code");
				return;
			}

			return handleApiError(res.error);
		}

		code = "";
		toast.success("Device approved");
	}
</script>

<div class="flex flex-col gap-3">
	<p class="max-w-md text-sm text-muted-foreground">
		Sign in on another device without signing in again. Start from the login
		screen there, then enter the code it generates.
	</p>

	<form class="flex flex-wrap items-end gap-2" onsubmit={claimCode}>
		<div class="flex flex-col gap-2">
			<Label for="quick-code">Code</Label>
			<Input
				id="quick-code"
				name="code"
				autocomplete="off"
				placeholder="ABCD-1234"
				class="w-48 font-mono tracking-widest uppercase"
				bind:value={code}
			/>
		</div>

		<Button type="submit" variant="outline" disabled={submitting || !code}>
			<QrCode size={14} />
			{submitting ? "Approving..." : "Approve Device"}
		</Button>
	</form>
</div>
