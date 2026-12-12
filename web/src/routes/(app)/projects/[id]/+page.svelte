<script lang="ts">
	import { goto, invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError } from "$lib";
	import type { ForgejoRefData, UpdateProjectBody } from "$lib/api/types";
	import { Badge, Button, Checkbox, Input, Label } from "$lib/components/ui";
	import BuildNowDialog from "$lib/components/BuildNowDialog.svelte";
	import FormItem from "$lib/components/FormItem.svelte";
	import HeroCard from "$lib/components/HeroCard.svelte";
	import RepoAvatar from "$lib/components/RepoAvatar.svelte";
	import SectionHeader from "$lib/components/SectionHeader.svelte";
	import Spacer from "$lib/components/Spacer.svelte";
	import Spinner from "$lib/components/Spinner.svelte";
	import { isRoleAdmin } from "$lib/utils";
	import {
		Activity,
		ArrowLeft,
		Box,
		Copy,
		GitBranch,
		Play,
		RefreshCw,
		Save,
		Tag,
		Trash2,
		Webhook,
	} from "@lucide/svelte";
	import { untrack } from "svelte";
	import { toast } from "svelte-sonner";

	let { data } = $props();

	const apiClient = getApiClient();

	const isAdmin = $derived(isRoleAdmin(data.user?.role ?? ""));

	const initial = untrack(() => data.project);

	let name = $state(initial.name);
	let slug = $state(initial.slug);
	let repoOwner = $state(initial.repoOwner);
	let repoName = $state(initial.repoName);
	let defaultBranch = $state(initial.defaultBranch);
	let image = $state(initial.image);
	let nixTarget = $state(initial.nixTarget);
	let tagPattern = $state(initial.tagPattern);
	let registryId = $state(initial.registryId);
	let buildTags = $state(initial.buildTags);
	let buildBranches = $state(initial.buildBranches);
	let promoteLatest = $state(initial.promoteLatest);
	let enabled = $state(initial.enabled);

	let webhookTargetIds = $state<string[]>(
		untrack(() => data.webhookTargetIds),
	);
	let savingWebhookTargets = $state(false);

	let webhookSecret = $state(initial.webhookSecret);
	let refreshingSecret = $state(false);

	const webhookURL =
		typeof window !== "undefined"
			? `${window.location.origin}/api/v1/webhooks/forgejo`
			: "/api/v1/webhooks/forgejo";

	async function copyValue(value: string, label: string) {
		try {
			await navigator.clipboard.writeText(value);
			toast.success(`${label} copied`);
		} catch {
			toast.error(`Could not copy ${label.toLowerCase()}`);
		}
	}

	async function refreshWebhookSecret() {
		if (
			!confirm(
				"Refresh the webhook secret? The old secret will stop working immediately.",
			)
		) {
			return;
		}

		refreshingSecret = true;

		const res = await apiClient.refreshProjectWebhookSecret(data.project.id);

		refreshingSecret = false;

		if (!res.success) {
			return handleApiError(res.error);
		}

		webhookSecret = res.data.project.webhookSecret;
		toast.success("Webhook secret refreshed");
		await invalidateAll();
	}

	let saving = $state(false);
	let deleting = $state(false);
	let buildOpen = $state(false);
	let refreshingMetadata = $state(false);

	async function refreshMetadata() {
		refreshingMetadata = true;

		const res = await apiClient.refreshProjectMetadata(data.project.id);

		refreshingMetadata = false;

		if (!res.success) {
			return handleApiError(res.error);
		}

		toast.success("Repository metadata refreshed");
		await invalidateAll();
	}

	const selectedRegistry = $derived(
		data.registries.find((registry) => registry.id === registryId) ?? null,
	);

	const fullImage = $derived(
		selectedRegistry && image
			? `${selectedRegistry.basePath}/${image.replace(/^\/+/, "")}`
			: image,
	);

	let tags = $state<ForgejoRefData[]>(untrack(() => data.tags));
	let tagsError = $state(untrack(() => data.tagsError));
	let tagsLoading = $state(false);
	let buildingTag = $state("");

	async function refreshTags() {
		tagsLoading = true;

		const res = await apiClient.getForgejoTags(
			data.project.repoOwner,
			data.project.repoName,
		);

		tagsLoading = false;

		if (!res.success) {
			tagsError = res.error.message;
			if (res.error.type !== "FORGEJO_UNAVAILABLE") {
				handleApiError(res.error);
			}
			return;
		}

		tagsError = "";
		tags = res.data.tags;
	}

	async function buildTag(tag: ForgejoRefData) {
		buildingTag = tag.name;

		const res = await apiClient.createBuild(data.project.id, {
			refType: "tag",
			refName: tag.name,
		});

		buildingTag = "";

		if (!res.success) {
			return handleApiError(res.error);
		}

		toast.success(`Build queued for ${tag.name}`);
		await invalidateAll();
		await goto(`/builds/${res.data.build.id}`);
	}

	function tagBuildState(tagName: string) {
		const matches = data.builds.filter(
			(build) => build.refType === "tag" && build.refName === tagName,
		);

		if (
			matches.some(
				(build) => build.status === "queued" || build.status === "running",
			)
		) {
			return { label: "building", variant: "secondary" as const };
		}

		if (matches.some((build) => build.status === "success")) {
			return { label: "built", variant: "default" as const };
		}

		if (matches.some((build) => build.status === "failed")) {
			return { label: "failed", variant: "destructive" as const };
		}

		return null;
	}

	function buildStatusVariant(status: string) {
		switch (status) {
			case "success":
				return "default" as const;
			case "running":
				return "secondary" as const;
			case "failed":
				return "destructive" as const;
			default:
				return "outline" as const;
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();

		saving = true;

		const body: UpdateProjectBody = {
			name,
			slug,
			repoOwner,
			repoName,
			defaultBranch,
			image,
			nixTarget,
			tagPattern,
			registryId,
			buildTags,
			buildBranches,
			promoteLatest,
			enabled,
		};

		const res = await apiClient.updateProject(data.project.id, body);

		saving = false;

		if (!res.success) {
			return handleApiError(res.error);
		}

		toast.success("Project saved");
		await invalidateAll();
	}

	function toggleWebhookTarget(targetId: string, checked: boolean) {
		if (checked) {
			if (!webhookTargetIds.includes(targetId)) {
				webhookTargetIds = [...webhookTargetIds, targetId];
			}
			return;
		}

		webhookTargetIds = webhookTargetIds.filter((id) => id !== targetId);
	}

	async function saveWebhookTargets() {
		savingWebhookTargets = true;

		const res = await apiClient.updateProjectWebhookTargets(data.project.id, {
			targetIds: webhookTargetIds,
		});

		savingWebhookTargets = false;

		if (!res.success) {
			return handleApiError(res.error);
		}

		toast.success("Webhook targets saved");
		await invalidateAll();
	}

	async function remove() {
		if (
			!confirm(
				`Delete "${data.project.name}"? This cannot be undone. Build history will be removed as well.`,
			)
		) {
			return;
		}

		deleting = true;

		const res = await apiClient.deleteProject(data.project.id);
		if (!res.success) {
			deleting = false;
			return handleApiError(res.error);
		}

		toast.success("Project deleted");
		await goto("/projects");
	}
</script>

<div class="flex flex-col gap-6">
	<div>
		<Button variant="ghost" size="sm" href="/projects">
			<ArrowLeft />
			Projects
		</Button>
	</div>

	<HeroCard class="section-home">
		<div class="flex flex-wrap items-start justify-between gap-4">
			<div class="flex min-w-0 items-center gap-4">
				<RepoAvatar src={data.project.avatarUrl} size="lg" />
				<div class="flex min-w-0 flex-col gap-1">
					<div class="flex flex-wrap items-center gap-2">
						<h1 class="truncate text-2xl font-bold">{data.project.name}</h1>
						{#if data.project.enabled}
							<Badge>Enabled</Badge>
						{:else}
							<Badge variant="outline">Paused</Badge>
						{/if}
					</div>
					<p class="font-mono text-xs text-muted-foreground">
						{data.project.slug}
					</p>
				</div>
			</div>

			<div
				class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground"
			>
				<span class="inline-flex items-center gap-1">
					<GitBranch size={13} />
					{data.project.repoOwner}/{data.project.repoName}
				</span>
				<span class="inline-flex items-center gap-1">
					<Box size={13} />
					{data.project.image}
				</span>

				{#if isAdmin}
					<Button type="button" size="sm" onclick={() => (buildOpen = true)}>
						<Play />
						Build now
					</Button>
				{/if}
			</div>
		</div>
	</HeroCard>

	<section>
		<SectionHeader count={tags.length}>
			<Tag />
			Versions
			{#snippet actions()}
				<Button
					type="button"
					size="sm"
					variant="outline"
					onclick={refreshTags}
					disabled={tagsLoading}
				>
					<RefreshCw class={tagsLoading ? "animate-spin" : ""} />
					Refresh
				</Button>
			{/snippet}
		</SectionHeader>

		<Spacer />

		{#if tagsError}
			<div
				class="rounded-lg border border-destructive/40 bg-destructive/5 p-4"
			>
				<p class="text-sm font-medium text-destructive">
					Could not load versions from Forgejo
				</p>
				<p class="mt-1 text-sm text-muted-foreground">{tagsError}</p>
			</div>
		{:else if tagsLoading && tags.length === 0}
			<div
				class="flex items-center justify-center gap-2 rounded-lg border p-8 text-sm text-muted-foreground"
			>
				<Spinner class="h-4 w-4" />
				Loading versions...
			</div>
		{:else if tags.length === 0}
			<div class="rounded-lg border border-dashed p-6 text-center">
				<p class="text-sm text-muted-foreground">
					No tags were returned by Forgejo.
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto rounded-lg border bg-card">
				<table class="w-full text-left text-sm">
					<thead>
						<tr class="text-muted-foreground">
							<th class="px-4 py-3 font-medium">Version</th>
							<th class="hidden px-4 py-3 font-medium sm:table-cell">
								Commit
							</th>
							<th class="hidden px-4 py-3 font-medium md:table-cell">
								Created
							</th>
							<th class="px-4 py-3 text-right font-medium">Build</th>
						</tr>
					</thead>
					<tbody>
						{#each tags as tag (tag.name)}
							{@const state = tagBuildState(tag.name)}
							<tr class="border-t">
								<td class="px-4 py-3">
									<div class="flex flex-wrap items-center gap-2">
										<span class="font-mono text-xs font-medium">
											{tag.name}
										</span>
										{#if state}
											<Badge variant={state.variant}>{state.label}</Badge>
										{/if}
										{#if data.project.latestVersion === tag.name}
											<Badge variant="secondary">latest</Badge>
										{/if}
									</div>
									{#if tag.message}
										<p
											class="mt-0.5 line-clamp-1 text-xs text-muted-foreground"
										>
											{tag.message}
										</p>
									{/if}
								</td>
								<td class="hidden px-4 py-3 font-mono text-xs sm:table-cell">
									{tag.commitSha.slice(0, 12)}
								</td>
								<td
									class="hidden px-4 py-3 text-xs text-muted-foreground md:table-cell"
								>
									{tag.created ? new Date(tag.created).toLocaleString() : "—"}
								</td>
								<td class="px-4 py-3 text-right">
									{#if isAdmin}
										<Button
											type="button"
											size="sm"
											variant="outline"
											onclick={() => buildTag(tag)}
											disabled={buildingTag === tag.name ||
												state?.label === "building"}
										>
											{#if buildingTag === tag.name}
												<Spinner class="h-3 w-3" />
											{:else}
												<Play size={13} />
											{/if}
											{state?.label === "built" ? "Rebuild" : "Build"}
										</Button>
									{:else if state}
										<Badge variant={state.variant}>{state.label}</Badge>
									{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</section>

	<section>
		<SectionHeader count={data.builds.length}>
			<Activity />
			Builds
			{#snippet actions()}
				{#if isAdmin}
					<Button
						type="button"
						size="sm"
						variant="outline"
						onclick={() => (buildOpen = true)}
					>
						<Play size={14} />
						Build now
					</Button>
				{/if}
			{/snippet}
		</SectionHeader>

		<Spacer />

		{#if data.builds.length === 0}
			<div class="rounded-lg border border-dashed p-6 text-center">
				<p class="text-sm text-muted-foreground">
					No builds yet. Queue a manual build or wait for a trigger.
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto rounded-lg border bg-card">
				<table class="w-full text-left text-sm">
					<thead>
						<tr class="text-muted-foreground">
							<th class="px-4 py-3 font-medium">Status</th>
							<th class="px-4 py-3 font-medium">Ref</th>
							<th class="hidden px-4 py-3 font-medium sm:table-cell">
								Version
							</th>
							<th class="hidden px-4 py-3 font-medium sm:table-cell">
								Trigger
							</th>
							<th class="px-4 py-3 font-medium">Created</th>
						</tr>
					</thead>
					<tbody>
						{#each data.builds as build (build.id)}
							<tr class="border-t">
								<td class="px-4 py-3">
									<a href={`/builds/${build.id}`}>
										<Badge variant={buildStatusVariant(build.status)}>
											{build.status}
										</Badge>
									</a>
								</td>
								<td class="px-4 py-3">
									<a
										href={`/builds/${build.id}`}
										class="font-mono text-xs hover:underline"
									>
										{build.refType}:{build.refName}
									</a>
								</td>
								<td class="hidden px-4 py-3 font-mono text-xs sm:table-cell">
									{build.version || "—"}
								</td>
								<td class="hidden px-4 py-3 text-xs sm:table-cell">
									{build.triggerType}
								</td>
								<td class="px-4 py-3 text-xs text-muted-foreground">
									{new Date(build.created).toLocaleString()}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</section>

	<form class="flex flex-col gap-6" onsubmit={save}>
		<section>
			<SectionHeader>
				<GitBranch />
				Repository
				{#snippet actions()}
					{#if isAdmin}
						<Button
							type="button"
							size="sm"
							variant="outline"
							onclick={refreshMetadata}
							disabled={refreshingMetadata}
						>
							<RefreshCw class={refreshingMetadata ? "animate-spin" : ""} />
							Refresh metadata
						</Button>
					{/if}
				{/snippet}
			</SectionHeader>

			<Spacer />

			<div
				class="grid grid-cols-1 gap-4 rounded-lg border bg-card p-4 sm:grid-cols-2"
			>
				<FormItem>
					<Label for="name">Name</Label>
					<Input id="name" bind:value={name} disabled={!isAdmin} />
				</FormItem>

				<FormItem>
					<Label for="slug">Slug</Label>
					<Input id="slug" bind:value={slug} disabled={!isAdmin} />
				</FormItem>

				<FormItem>
					<Label for="repoOwner">Repository owner</Label>
					<Input id="repoOwner" bind:value={repoOwner} disabled={!isAdmin} />
				</FormItem>

				<FormItem>
					<Label for="repoName">Repository name</Label>
					<Input id="repoName" bind:value={repoName} disabled={!isAdmin} />
				</FormItem>

				<FormItem>
					<Label for="defaultBranch">Default branch</Label>
					<Input
						id="defaultBranch"
						bind:value={defaultBranch}
						disabled={!isAdmin}
					/>
				</FormItem>

				<FormItem>
					<Label for="image">Image name</Label>
					<Input
						id="image"
						bind:value={image}
						disabled={!isAdmin}
						placeholder="refinery-test-images"
					/>
					{#if fullImage}
						<p class="font-mono text-xs text-muted-foreground">
							{fullImage}
						</p>
					{/if}
				</FormItem>
			</div>
		</section>

		<section>
			<SectionHeader>
				<Tag />
				Build and triggers
			</SectionHeader>

			<Spacer />

			<div class="flex flex-col gap-4 rounded-lg border bg-card p-4">
				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<FormItem>
						<Label for="nixTarget">Nix target</Label>
						<Input id="nixTarget" bind:value={nixTarget} disabled={!isAdmin} />
					</FormItem>

					<FormItem>
						<Label for="tagPattern">Tag pattern</Label>
						<Input
							id="tagPattern"
							bind:value={tagPattern}
							disabled={!isAdmin}
							placeholder="^[0-9]+[.][0-9]+[.][0-9]+$"
						/>
					</FormItem>
				</div>

				<div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
					<label class="flex items-center gap-2 text-sm">
						<input
							type="checkbox"
							bind:checked={buildTags}
							disabled={!isAdmin}
							class="size-4"
						/>
						Build new tags
					</label>
					<label class="flex items-center gap-2 text-sm">
						<input
							type="checkbox"
							bind:checked={buildBranches}
							disabled={!isAdmin}
							class="size-4"
						/>
						Build default branch
					</label>
					<label class="flex items-center gap-2 text-sm">
						<input
							type="checkbox"
							bind:checked={promoteLatest}
							disabled={!isAdmin}
							class="size-4"
						/>
						Promote to latest
					</label>
					<label class="flex items-center gap-2 text-sm">
						<input
							type="checkbox"
							bind:checked={enabled}
							disabled={!isAdmin}
							class="size-4"
						/>
						Enabled
					</label>
				</div>

				<div
					class="grid grid-cols-1 gap-3 border-t pt-4 text-sm sm:grid-cols-3"
				>
					<div class="flex flex-col">
						<span class="text-muted-foreground">Last seen tag</span>
						<span class="font-mono">{data.project.lastSeenTag || "—"}</span>
					</div>
					<div class="flex flex-col">
						<span class="text-muted-foreground">Latest version</span>
						<span class="font-mono">{data.project.latestVersion || "—"}</span>
					</div>
					<div class="flex flex-col">
						<span class="text-muted-foreground">Last polled</span>
						<span>
							{data.project.lastPolledAt
								? new Date(data.project.lastPolledAt).toLocaleString()
								: "Never"}
						</span>
					</div>
					<div class="flex flex-col">
						<span class="text-muted-foreground">Created</span>
						<span>{new Date(data.project.created).toLocaleString()}</span>
					</div>
				</div>
			</div>
		</section>

		<section>
			<SectionHeader>
				<Box />
				Registry
			</SectionHeader>

			<Spacer />

			<div class="flex flex-col gap-4 rounded-lg border bg-card p-4">
				<FormItem>
					<Label for="registryId">Registry</Label>
					<select
						id="registryId"
						class="h-9 rounded-md border border-input bg-transparent px-3 text-sm"
						bind:value={registryId}
						disabled={!isAdmin}
					>
						<option value="">No registry (full image, no credentials)</option>
						{#each data.registries as registry (registry.id)}
							<option value={registry.id}>
								{registry.name} — {registry.basePath}
							</option>
						{/each}
					</select>
					{#if data.registries.length === 0}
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

				<div class="text-xs text-muted-foreground">
					{#if selectedRegistry}
						<span class="font-mono">{fullImage}</span>
					{:else}
						The image is used as a full reference and no registry credentials
						are sent.
					{/if}
				</div>
			</div>
		</section>

		<section>
			<SectionHeader count={webhookTargetIds.length}>
				<Webhook />
				Update webhooks
				{#snippet actions()}
					{#if isAdmin}
						<Button
							size="sm"
							variant="outline"
							type="button"
							disabled={savingWebhookTargets}
							onclick={saveWebhookTargets}
						>
							<Save />
							Save
						</Button>
					{/if}
				{/snippet}
			</SectionHeader>

			<Spacer />

			<div class="flex flex-col gap-3 rounded-lg border bg-card p-4">
				{#if data.webhookTargets.length === 0}
					<p class="text-xs text-muted-foreground">
						No webhook targets configured. Add one under
						<a
							href="/server/webhook-targets"
							class="underline underline-offset-2"
						>
							Server → Webhooks
						</a>.
					</p>
				{:else}
					{#each data.webhookTargets as target (target.id)}
						<div class="flex items-start gap-3 rounded-md border p-3">
							<Checkbox
								checked={webhookTargetIds.includes(target.id)}
								onCheckedChange={(checked) =>
									toggleWebhookTarget(target.id, checked === true)}
								disabled={!isAdmin}
							/>

							<div class="flex min-w-0 flex-col gap-1">
								<div class="flex flex-wrap items-center gap-2">
									<span class="text-sm font-medium">{target.name}</span>
									{#if !target.enabled}
										<Badge variant="outline">Disabled</Badge>
									{/if}
								</div>
								<span class="truncate font-mono text-xs text-muted-foreground">
									{target.url}
								</span>
							</div>
						</div>
					{/each}
				{/if}
			</div>
		</section>

		<section>
			<SectionHeader>
				<Webhook />
				Webhook
			</SectionHeader>

			<Spacer />

			<div class="flex flex-col gap-4 rounded-lg border bg-card p-4">
				<FormItem>
					<Label for="webhook-url">Webhook URL</Label>
					<div class="flex items-center gap-2">
						<Input
							id="webhook-url"
							readonly
							value={webhookURL}
							class="font-mono text-xs"
						/>
						<Button
							type="button"
							variant="outline"
							size="icon"
							title="Copy webhook URL"
							onclick={() => copyValue(webhookURL, "Webhook URL")}
						>
							<Copy size={16} />
						</Button>
					</div>
				</FormItem>

				<FormItem>
					<Label for="webhook-secret">Secret</Label>
					<div class="flex flex-wrap items-center gap-2">
						<Input
							id="webhook-secret"
							readonly
							value={webhookSecret || "—"}
							class="min-w-0 flex-1 font-mono text-xs"
						/>
						<Button
							type="button"
							variant="outline"
							size="icon"
							title="Copy webhook secret"
							disabled={!webhookSecret}
							onclick={() => copyValue(webhookSecret, "Webhook secret")}
						>
							<Copy size={16} />
						</Button>
						{#if isAdmin}
							<Button
								type="button"
								variant="outline"
								onclick={refreshWebhookSecret}
								disabled={refreshingSecret}
							>
								<RefreshCw class={refreshingSecret ? "animate-spin" : ""} />
								Refresh secret
							</Button>
						{/if}
					</div>
					<p class="text-xs text-muted-foreground">
						Use this as the secret on the Forgejo webhook for this repository.
						Refreshing invalidates the old secret immediately.
					</p>
				</FormItem>
			</div>
		</section>

		{#if isAdmin}
			<div class="flex flex-wrap items-center justify-between gap-3">
				<Button type="submit" disabled={saving}>
					<Save />
					Save changes
					{#if saving}
						<Spinner class="h-4 w-4" />
					{/if}
				</Button>

				<Button
					type="button"
					variant="destructive"
					onclick={remove}
					disabled={deleting}
				>
					<Trash2 />
					Delete project
					{#if deleting}
						<Spinner class="h-4 w-4" />
					{/if}
				</Button>
			</div>
		{/if}
	</form>
</div>

<BuildNowDialog
	bind:open={buildOpen}
	projectId={data.project.id}
	repoOwner={data.project.repoOwner}
	repoName={data.project.repoName}
	defaultBranch={data.project.defaultBranch}
/>
