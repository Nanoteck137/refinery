<script lang="ts">
	import { goto, invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError } from "$lib";
	import type { ForgejoRefData } from "$lib/api/types";
	import { Button, Dialog, Input, Label } from "$lib/components/ui";
	import FormItem from "$lib/components/FormItem.svelte";
	import Spinner from "$lib/components/Spinner.svelte";
	import { Hammer } from "@lucide/svelte";
	import { toast } from "svelte-sonner";

	export type Props = {
		open: boolean;
		projectId: string;
		repoOwner: string;
		repoName: string;
		defaultBranch: string;
	};

	let {
		open = $bindable(),
		projectId,
		repoOwner,
		repoName,
		defaultBranch,
	}: Props = $props();

	const apiClient = getApiClient();

	let loading = $state(false);
	let tags = $state<ForgejoRefData[]>([]);
	let branches = $state<ForgejoRefData[]>([]);
	let refType = $state("tag");
	let refName = $state("");
	let error = $state("");
	let submitting = $state(false);

	const refs = $derived(refType === "tag" ? tags : branches);

	async function loadRefs() {
		loading = true;
		error = "";

		const [tagsRes, branchesRes] = await Promise.all([
			apiClient.getForgejoTags(repoOwner, repoName),
			apiClient.getForgejoBranches(repoOwner, repoName),
		]);

		loading = false;

		if (!tagsRes.success || !branchesRes.success) {
			error = "Could not load refs from Forgejo.";
			return;
		}

		tags = tagsRes.data.tags;
		branches = branchesRes.data.branches;

		if (tags.length > 0) {
			refType = "tag";
			refName = tags[0].name;
		} else if (branches.length > 0) {
			refType = "branch";
			refName = defaultBranch || branches[0].name;
		} else {
			refType = "branch";
			refName = defaultBranch;
		}
	}

	$effect(() => {
		if (open) {
			loadRefs();
		}
	});

	function changeRefType() {
		if (refType === "commit") {
			refName = "";
			return;
		}

		const list = refType === "tag" ? tags : branches;
		refName = list.length > 0 ? list[0].name : "";
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();

		submitting = true;

		const res = await apiClient.createBuild(projectId, {
			refType,
			refName,
		});

		submitting = false;

		if (!res.success) {
			return handleApiError(res.error);
		}

		open = false;
		toast.success("Build queued");
		await invalidateAll();
		await goto(`/builds/${res.data.build.id}`);
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<div class="flex items-center gap-3">
				<div
					class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-linear-to-tr from-logo-1 via-logo-2 to-logo-3"
				>
					<Hammer size={18} class="text-white" />
				</div>
				<div>
					<Dialog.Title>Build now</Dialog.Title>
					<Dialog.Description>
						Queue a manual build for a tag, branch or commit.
					</Dialog.Description>
				</div>
			</div>
		</Dialog.Header>

		<form class="flex flex-col gap-4" onsubmit={submit}>
			<FormItem>
				<Label for="build-ref-type">Ref type</Label>
				<select
					id="build-ref-type"
					class="h-9 rounded-md border border-input bg-transparent px-3 text-sm"
					bind:value={refType}
					onchange={changeRefType}
				>
					<option value="tag">Tag</option>
					<option value="branch">Branch</option>
					<option value="commit">Commit</option>
				</select>
			</FormItem>

			<FormItem>
				<Label for="build-ref">Ref</Label>
				{#if refType === "commit"}
					<Input
						id="build-ref"
						bind:value={refName}
						placeholder="Commit SHA"
					/>
				{:else if loading}
					<div class="flex items-center gap-2 text-sm text-muted-foreground">
						<Spinner class="h-4 w-4" />
						Loading refs...
					</div>
				{:else if refs.length === 0}
					<Input
						id="build-ref"
						bind:value={refName}
						placeholder={refType === "tag" ? "v1.0.0" : defaultBranch}
					/>
				{:else}
					<select
						id="build-ref"
						class="h-9 rounded-md border border-input bg-transparent px-3 text-sm"
						bind:value={refName}
					>
						{#each refs as ref (ref.name)}
							<option value={ref.name}>{ref.name}</option>
						{/each}
					</select>
				{/if}
			</FormItem>

			{#if error}
				<p class="text-sm text-destructive">{error}</p>
			{/if}

			<Dialog.Footer>
				<Button type="button" variant="outline" onclick={() => (open = false)}>
					Cancel
				</Button>
				<Button type="submit" disabled={submitting || !refName}>
					<Hammer />
					Queue build
					{#if submitting}
						<Spinner class="h-4 w-4" />
					{/if}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
