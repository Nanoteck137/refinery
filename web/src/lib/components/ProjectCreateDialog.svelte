<script lang="ts">
	import { invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError } from "$lib";
	import type { ForgejoRepositoryData, RegistryData } from "$lib/api/types";
	import { Button, Dialog, Input, Label } from "$lib/components/ui";
	import ForgejoRepoPicker from "$lib/components/ForgejoRepoPicker.svelte";
	import FormItem from "$lib/components/FormItem.svelte";
	import Spinner from "$lib/components/Spinner.svelte";
	import { GitFork, Hammer } from "@lucide/svelte";
	import { toast } from "svelte-sonner";

	export type Props = {
		open: boolean;
	};

	let { open = $bindable() }: Props = $props();

	const apiClient = getApiClient();

	let name = $state("");
	let slug = $state("");
	let repoOwner = $state("");
	let repoName = $state("");
	let defaultBranch = $state("main");
	let image = $state("");
	let nixTarget = $state(".#docker");
	let tagPattern = $state("");
	let buildTags = $state(true);
	let buildBranches = $state(false);
	let promoteLatest = $state(false);
	let enabled = $state(true);
	let submitting = $state(false);
	let pickerOpen = $state(false);

	let registries = $state<RegistryData[]>([]);
	let registryId = $state("");
	let loadingRegistries = $state(false);

	const selectedRegistry = $derived(
		registries.find((registry) => registry.id === registryId) ?? null,
	);

	const fullImage = $derived(
		selectedRegistry && image
			? `${selectedRegistry.basePath}/${image.replace(/^\/+/, "")}`
			: image,
	);

	async function loadRegistries() {
		loadingRegistries = true;

		const res = await apiClient.getRegistries();

		loadingRegistries = false;

		if (!res.success) {
			return;
		}

		registries = res.data.registries;

		if (!registryId && registries.length > 0) {
			registryId = registries[0].id;
		}
	}

	function suggestImage(repo: ForgejoRepositoryData) {
		return repo.name;
	}

	function applyRepo(repo: ForgejoRepositoryData) {
		name = repo.name;
		repoOwner = repo.owner;
		repoName = repo.name;
		defaultBranch = repo.defaultBranch || "main";
		image = suggestImage(repo);
	}

	function reset() {
		name = "";
		slug = "";
		repoOwner = "";
		repoName = "";
		defaultBranch = "main";
		image = "";
		nixTarget = ".#docker";
		tagPattern = "";
		registryId = "";
		buildTags = true;
		buildBranches = false;
		promoteLatest = false;
		enabled = true;
		submitting = false;
	}

	$effect(() => {
		if (open) {
			reset();
			loadRegistries();
		}
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();

		submitting = true;

		const res = await apiClient.createProject({
			name,
			slug: slug.trim() || undefined,
			repoOwner,
			repoName,
			defaultBranch: defaultBranch.trim() || undefined,
			image,
			nixTarget: nixTarget.trim() || undefined,
			tagPattern,
			registryId: registryId || undefined,
			buildTags,
			buildBranches,
			promoteLatest,
			enabled,
		});

		submitting = false;

		if (!res.success) {
			return handleApiError(res.error);
		}

		open = false;
		toast.success("Project created");
		invalidateAll();
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
		<Dialog.Header>
			<div class="flex flex-wrap items-start justify-between gap-3">
				<div class="flex items-center gap-3">
					<div
						class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-linear-to-tr from-logo-1 via-logo-2 to-logo-3"
					>
						<Hammer size={18} class="text-white" />
					</div>
					<div>
						<Dialog.Title>New Project</Dialog.Title>
						<Dialog.Description>
							Connect a Forgejo repository to a Nix image output.
						</Dialog.Description>
					</div>
				</div>

				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={() => (pickerOpen = true)}
				>
					<GitFork />
					Browse Forgejo
				</Button>
			</div>
		</Dialog.Header>

		<form class="flex flex-col gap-5" onsubmit={submit}>
			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
				<FormItem>
					<Label for="project-name">Name</Label>
					<Input id="project-name" bind:value={name} placeholder="Tunebook" />
				</FormItem>

				<FormItem>
					<Label for="project-slug">Slug</Label>
					<Input
						id="project-slug"
						bind:value={slug}
						placeholder="Generated from name"
					/>
				</FormItem>

				<FormItem>
					<Label for="project-repo-owner">Repository owner</Label>
					<Input
						id="project-repo-owner"
						bind:value={repoOwner}
						placeholder="nanoteck137"
					/>
				</FormItem>

				<FormItem>
					<Label for="project-repo-name">Repository name</Label>
					<Input
						id="project-repo-name"
						bind:value={repoName}
						placeholder="tunebook"
					/>
				</FormItem>

				<FormItem>
					<Label for="project-default-branch">Default branch</Label>
					<Input id="project-default-branch" bind:value={defaultBranch} />
				</FormItem>

				<FormItem class="sm:col-span-2">
					<Label for="project-registry">Registry</Label>
					<select
						id="project-registry"
						class="h-9 rounded-md border border-input bg-transparent px-3 text-sm"
						bind:value={registryId}
						disabled={loadingRegistries}
					>
						<option value="">No registry (full image, no credentials)</option>
						{#each registries as registry (registry.id)}
							<option value={registry.id}>
								{registry.name} — {registry.basePath}
							</option>
						{/each}
					</select>
					{#if loadingRegistries}
						<p class="text-xs text-muted-foreground">Loading registries...</p>
					{:else if registries.length === 0}
						<p class="text-xs text-muted-foreground">
							No registries configured. Add one under
							<a
								href="/server/registries"
								class="underline underline-offset-2"
							>
								Server → Registries
							</a>.
						</p>
					{/if}
				</FormItem>

				<FormItem>
					<Label for="project-image">Image</Label>
					<Input
						id="project-image"
						bind:value={image}
						placeholder="refinery-test-images"
					/>
					{#if fullImage}
						<p class="font-mono text-xs text-muted-foreground">{fullImage}</p>
					{/if}
				</FormItem>

				<FormItem>
					<Label for="project-nix-target">Nix target</Label>
					<Input id="project-nix-target" bind:value={nixTarget} />
				</FormItem>

				<FormItem>
					<Label for="project-tag-pattern">Tag pattern</Label>
					<Input
						id="project-tag-pattern"
						bind:value={tagPattern}
						placeholder="^[0-9]+[.][0-9]+[.][0-9]+$"
					/>
				</FormItem>
			</div>

			<div class="grid grid-cols-1 gap-2 rounded-lg border p-4 sm:grid-cols-2">
				<label class="flex items-center gap-2 text-sm">
					<input type="checkbox" bind:checked={buildTags} class="size-4" />
					Build new tags
				</label>
				<label class="flex items-center gap-2 text-sm">
					<input type="checkbox" bind:checked={buildBranches} class="size-4" />
					Build default branch
				</label>
				<label class="flex items-center gap-2 text-sm">
					<input type="checkbox" bind:checked={promoteLatest} class="size-4" />
					Promote to latest
				</label>
				<label class="flex items-center gap-2 text-sm">
					<input type="checkbox" bind:checked={enabled} class="size-4" />
					Enabled
				</label>
			</div>

			<Dialog.Footer>
				<Button type="button" variant="outline" onclick={() => (open = false)}>
					Cancel
				</Button>
				<Button type="submit" disabled={submitting}>
					Create project
					{#if submitting}
						<Spinner class="h-4 w-4" />
					{/if}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<ForgejoRepoPicker bind:open={pickerOpen} onSelect={applyRepo} />
