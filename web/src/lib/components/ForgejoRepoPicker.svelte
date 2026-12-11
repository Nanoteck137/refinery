<script lang="ts">
	import { getApiClient, handleApiError } from "$lib";
	import type { ForgejoRepositoryData } from "$lib/api/types";
	import { Badge, Button, Dialog, Input } from "$lib/components/ui";
	import RepoAvatar from "$lib/components/RepoAvatar.svelte";
	import Spinner from "$lib/components/Spinner.svelte";
	import {
		Archive,
		GitBranch,
		GitFork,
		Lock,
		RefreshCw,
		Search,
	} from "@lucide/svelte";

	export type Props = {
		open: boolean;
		onSelect: (repo: ForgejoRepositoryData) => void;
	};

	let { open = $bindable(), onSelect }: Props = $props();

	const apiClient = getApiClient();

	let loading = $state(false);
	let error = $state("");
	let repos = $state<ForgejoRepositoryData[]>([]);
	let filter = $state("");

	const filtered = $derived(
		repos.filter((repo) => {
			const query = filter.trim().toLowerCase();
			if (!query) return true;

			return (
				repo.fullName.toLowerCase().includes(query) ||
				repo.description.toLowerCase().includes(query)
			);
		}),
	);

	async function loadRepos() {
		loading = true;
		error = "";

		const res = await apiClient.getForgejoRepositories();

		loading = false;

		if (!res.success) {
			error = res.error.message;
			if (res.error.type !== "FORGEJO_UNAVAILABLE") {
				handleApiError(res.error);
			}
			return;
		}

		repos = res.data.repositories;
	}

	$effect(() => {
		if (open) {
			loadRepos();
		}
	});

	function selectRepo(repo: ForgejoRepositoryData) {
		onSelect(repo);
		open = false;
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-2xl">
		<Dialog.Header>
			<div class="flex flex-wrap items-start justify-between gap-3">
				<div>
					<Dialog.Title>Forgejo repositories</Dialog.Title>
					<Dialog.Description>
						Choose a repository to prefill the project.
					</Dialog.Description>
				</div>
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={loadRepos}
					disabled={loading}
				>
					<RefreshCw class={loading ? "animate-spin" : ""} />
					Refresh
				</Button>
			</div>
		</Dialog.Header>

		<div class="flex flex-col gap-3">
			<div class="relative">
				<Search
					size={16}
					class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted-foreground"
				/>
				<Input
					class="pl-9"
					placeholder="Filter repositories..."
					bind:value={filter}
				/>
			</div>

			{#if loading}
				<div class="flex items-center justify-center gap-3 py-12 text-sm text-muted-foreground">
					<Spinner class="h-5 w-5" />
					Loading repositories...
				</div>
			{:else if error}
				<div class="rounded-lg border border-destructive/40 bg-destructive/5 p-4">
					<p class="text-sm font-medium text-destructive">
						Could not load repositories
					</p>
					<p class="mt-1 text-sm text-muted-foreground">{error}</p>
					<p class="mt-3 text-xs text-muted-foreground">
						Set <code>forgejo.token</code> for every accessible repository, or
						<code>forgejo.username</code> for public repositories only.
					</p>
				</div>
			{:else if filtered.length === 0}
				<div class="rounded-lg border border-dashed p-8 text-center">
					<p class="text-sm text-muted-foreground">
						{repos.length === 0
							? "No repositories were returned by Forgejo."
							: "No repositories match the filter."}
					</p>
				</div>
			{:else}
				<div class="flex max-h-[55vh] flex-col divide-y overflow-y-auto rounded-lg border">
					{#each filtered as repo (repo.id)}
						<button
							type="button"
							class="flex w-full items-start gap-3 p-3 text-left transition-colors hover:bg-accent/50"
							onclick={() => selectRepo(repo)}
						>
							<RepoAvatar src={repo.avatarUrl} class="mt-0.5" />

							<div class="flex min-w-0 flex-1 flex-col gap-1">
								<div class="flex flex-wrap items-center gap-2">
									<span class="text-sm font-medium">{repo.name}</span>
									{#if repo.private}
										<Badge variant="secondary">
											<Lock size={11} />
											Private
										</Badge>
									{/if}
									{#if repo.fork}
										<Badge variant="outline">
											<GitFork size={11} />
											Fork
										</Badge>
									{/if}
									{#if repo.archived}
										<Badge variant="outline">
											<Archive size={11} />
											Archived
										</Badge>
									{/if}
									{#if repo.empty}
										<Badge variant="outline">Empty</Badge>
									{/if}
								</div>

								<span class="font-mono text-xs text-muted-foreground">
									{repo.fullName}
								</span>

								{#if repo.description}
									<span class="line-clamp-1 text-xs text-muted-foreground">
										{repo.description}
									</span>
								{/if}

								<span class="mt-1 inline-flex items-center gap-1 text-xs text-muted-foreground">
									<GitBranch size={12} />
									{repo.defaultBranch || "main"}
								</span>
							</div>
						</button>
					{/each}
				</div>
			{/if}
		</div>
	</Dialog.Content>
</Dialog.Root>
