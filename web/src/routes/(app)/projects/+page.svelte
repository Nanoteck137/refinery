<script lang="ts">
	import { isRoleAdmin } from "$lib/utils";
	import { Badge, Button } from "$lib/components/ui";
	import HeroCard from "$lib/components/HeroCard.svelte";
	import HeroIcon from "$lib/components/HeroIcon.svelte";
	import ProjectCreateDialog from "$lib/components/ProjectCreateDialog.svelte";
	import RepoAvatar from "$lib/components/RepoAvatar.svelte";
	import {
		Box,
		GitBranch,
		Hammer,
		Plus,
		Tag,
	} from "@lucide/svelte";

	let { data } = $props();

	let createOpen = $state(false);

	const isAdmin = $derived(isRoleAdmin(data.user?.role ?? ""));
</script>

<div class="flex flex-col gap-6">
	<HeroCard class="section-home">
		<div class="flex flex-wrap items-center justify-between gap-4">
			<div class="flex items-center gap-4">
				<HeroIcon><Hammer /></HeroIcon>
				<div class="flex min-w-0 flex-col">
					<h1 class="text-2xl font-bold">Projects</h1>
					<p class="text-sm text-muted-foreground">
						{data.projects.length} project(s) configured
					</p>
				</div>
			</div>

			{#if isAdmin}
				<Button onclick={() => (createOpen = true)}>
					<Plus />
					New Project
				</Button>
			{/if}
		</div>
	</HeroCard>

	{#if data.projects.length === 0}
		<div
			class="flex flex-col items-center gap-4 rounded-lg border border-dashed p-8 text-center sm:p-12"
		>
			<div
				class="flex h-16 w-16 items-center justify-center rounded-full bg-accent"
			>
				<Plus class="size-7 text-primary" />
			</div>
			<div class="flex max-w-lg flex-col gap-2">
				<h2 class="text-xl font-semibold">No projects configured</h2>
				<p class="text-sm text-muted-foreground">
					A project maps a Forgejo repository to an image name and a Nix flake
					target. Add one to start tracking versions.
				</p>
			</div>
			{#if isAdmin}
				<Button onclick={() => (createOpen = true)}>
					<Plus />
					Add project
				</Button>
			{:else}
				<p class="text-xs text-muted-foreground">
					Ask an administrator to add a project.
				</p>
			{/if}
		</div>
	{:else}
		<div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
			{#each data.projects as project (project.id)}
				<a
					href={`/projects/${project.id}`}
					class="group flex flex-col gap-4 rounded-lg border bg-card p-5 transition-colors hover:border-primary/50"
				>
					<div class="flex items-start gap-3">
						<RepoAvatar src={project.avatarUrl} size="sm" />
						<div class="flex min-w-0 flex-col gap-1">
							<div class="flex flex-wrap items-center gap-2">
								<h2 class="truncate text-lg font-semibold">
									{project.name}
								</h2>
								{#if !project.enabled}
									<Badge variant="outline">Paused</Badge>
								{:else}
									<Badge>Enabled</Badge>
								{/if}
							</div>
							<p class="truncate font-mono text-xs text-muted-foreground">
								{project.repoOwner}/{project.repoName}
							</p>
						</div>
					</div>

					<div class="flex items-center gap-2 text-sm">
						<Box size={15} class="shrink-0 text-muted-foreground" />
						<span class="truncate font-mono text-xs">{project.fullImage}</span>
					</div>
					{#if project.registryName}
						<span class="text-xs text-muted-foreground">
							Registry: {project.registryName}
						</span>
					{/if}

					<div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
						<span class="inline-flex items-center gap-1">
							<Tag size={13} />
							{project.tagPattern || "all tags"}
						</span>
						<span class="inline-flex items-center gap-1">
							<GitBranch size={13} />
							{project.defaultBranch}
						</span>
						<span class="font-mono">{project.nixTarget}</span>
					</div>

					<div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
						{#if project.buildTags}
							<Badge variant="secondary">Tags</Badge>
						{/if}
						{#if project.buildBranches}
							<Badge variant="secondary">Branches</Badge>
						{/if}
						{#if project.promoteLatest}
							<Badge variant="secondary">Latest</Badge>
						{/if}
						{#if project.lastSeenTag}
							<span class="ml-auto">
								Last tag: <span class="font-mono">{project.lastSeenTag}</span>
							</span>
						{/if}
					</div>
				</a>
			{/each}
		</div>
	{/if}
</div>

<ProjectCreateDialog bind:open={createOpen} />
