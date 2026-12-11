<script lang="ts">
	import {
		Activity,
		Box,
		GitBranch,
		Hammer,
		ListChecks,
		Plus,
		Server,
	} from "@lucide/svelte";
	import { Badge, Button } from "$lib/components/ui";
	import HeroCard from "$lib/components/HeroCard.svelte";
	import HeroIcon from "$lib/components/HeroIcon.svelte";
	import RepoAvatar from "$lib/components/RepoAvatar.svelte";
	import SectionHeader from "$lib/components/SectionHeader.svelte";
	import Spacer from "$lib/components/Spacer.svelte";

	let { data } = $props();

	function greeting() {
		const h = new Date().getHours();
		if (h < 5) return "Working late";
		if (h < 12) return "Good morning";
		if (h < 17) return "Good afternoon";
		if (h < 21) return "Good evening";
		return "Good night";
	}

	const tiles = $derived([
		{
			icon: Hammer,
			label: "Projects",
			value: data.stats?.projects ?? 0,
		},
		{
			icon: Activity,
			label: "Builds running",
			value: data.stats?.jobsRunning ?? 0,
		},
		{
			icon: ListChecks,
			label: "Builds queued",
			value: data.stats?.jobsPending ?? 0,
		},
		{
			icon: Server,
			label: "Users",
			value: data.stats?.users ?? 0,
		},
	]);
</script>

<div class="flex flex-col gap-8">
	<HeroCard
		class="section-home"
		innerClass="gap-4 sm:flex-row sm:items-center sm:justify-between"
	>
		<div class="flex min-w-0 items-center gap-4">
			<HeroIcon size="lg"><Hammer /></HeroIcon>
			<div class="flex min-w-0 flex-col gap-1">
				<p
					class="text-xs font-semibold tracking-wider text-muted-foreground uppercase"
				>
					{greeting()}
				</p>
				<h1 class="truncate text-2xl font-bold sm:text-3xl">
					{data.user?.displayName}
				</h1>
				<p class="text-sm text-muted-foreground">
					Automated Nix builds and Docker image publishing.
				</p>
			</div>
		</div>

		<div class="flex flex-wrap gap-2">
			<Button variant="outline" href="/projects">
				<Hammer />
				Projects
			</Button>
			<Button variant="outline" href="/server/jobs">
				<ListChecks />
				Jobs
			</Button>
			<Button variant="outline" href="/server">
				<Server />
				Server
			</Button>
		</div>
	</HeroCard>

	<section>
		<SectionHeader>
			<Activity />
			Overview
		</SectionHeader>

		<Spacer />

		<div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4">
			{#each tiles as tile (tile.label)}
				<div class="flex flex-col gap-2 rounded-lg border bg-card p-4">
					<div class="flex items-center gap-2 text-sm text-muted-foreground">
						<tile.icon size={16} />
						<span>{tile.label}</span>
					</div>
					<span class="text-2xl font-bold">{tile.value}</span>
				</div>
			{/each}
		</div>
	</section>

	<section>
		<SectionHeader count={data.projects.length}>
			<Hammer />
			Projects
			{#snippet actions()}
				<Button variant="outline" size="sm" href="/projects">
					View all
				</Button>
			{/snippet}
		</SectionHeader>

		<Spacer />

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
					<h2 class="text-xl font-semibold">No projects yet</h2>
					<p class="text-sm text-muted-foreground">
						Projects connect a Forgejo repository to a Nix flake output and a
						registry image.
					</p>
				</div>
				<Button href="/projects">
					<Plus />
					Add project
				</Button>
			</div>
		{:else}
			<div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
				{#each data.projects.slice(0, 6) as project (project.id)}
					<a
						href={`/projects/${project.id}`}
						class="group flex flex-col gap-3 rounded-lg border bg-card p-5 transition-colors hover:border-primary/50"
					>
						<div class="flex items-start gap-3">
							<RepoAvatar src={project.avatarUrl} size="sm" />
							<div class="flex min-w-0 flex-col gap-1">
								<div class="flex flex-wrap items-center gap-2">
									<h3 class="truncate text-lg font-semibold">
										{project.name}
									</h3>
									{#if project.enabled}
										<Badge>Enabled</Badge>
									{:else}
										<Badge variant="outline">Paused</Badge>
									{/if}
								</div>
								<p class="inline-flex items-center gap-1 truncate font-mono text-xs text-muted-foreground">
									<GitBranch size={12} />
									{project.repoOwner}/{project.repoName}
								</p>
							</div>
						</div>

						<div class="flex items-center gap-2 text-sm">
							<Box size={15} class="shrink-0 text-muted-foreground" />
							<span class="truncate font-mono text-xs">
								{project.fullImage}
							</span>
						</div>

						<div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
							{#if project.registryName}
								<span>Registry: {project.registryName}</span>
							{/if}
							{#if project.latestVersion}
								<span>&middot; latest: {project.latestVersion}</span>
							{/if}
							{#if project.lastSeenTag}
								<span>&middot; last tag: {project.lastSeenTag}</span>
							{/if}
						</div>
					</a>
				{/each}
			</div>
		{/if}
	</section>
</div>
