<script lang="ts">
	import { goto, invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError } from "$lib";
	import type { BuildData } from "$lib/api/types";
	import { Badge, Button } from "$lib/components/ui";
	import HeroCard from "$lib/components/HeroCard.svelte";
	import HeroIcon from "$lib/components/HeroIcon.svelte";
	import SectionHeader from "$lib/components/SectionHeader.svelte";
	import Spacer from "$lib/components/Spacer.svelte";
	import Spinner from "$lib/components/Spinner.svelte";
	import { isRoleAdmin } from "$lib/utils";
	import {
		ArrowLeft,
		FileText,
		Hammer,
		RefreshCw,
		RotateCcw,
	} from "@lucide/svelte";
	import { onMount, untrack } from "svelte";
	import { toast } from "svelte-sonner";

	let { data } = $props();

	const apiClient = getApiClient();
	const isAdmin = $derived(isRoleAdmin(data.user?.role ?? ""));

	let build = $state<BuildData>(untrack(() => data.build));
	let log = $state("");
	let logError = $state("");
	let refreshing = $state(false);
	let streaming = $state(false);
	let retrying = $state(false);

	let logElement: HTMLPreElement | undefined = $state();

	let eventSource: EventSource | null = null;
	let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
	let pollTimer: ReturnType<typeof setInterval> | null = null;
	let streamFailures = 0;
	let stopped = false;

	function statusVariant(status: string) {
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

	const isActive = $derived(
		build.status === "queued" || build.status === "running",
	);

	function parseEvent(event: Event): Record<string, unknown> | null {
		try {
			return JSON.parse((event as MessageEvent).data);
		} catch {
			return null;
		}
	}

	async function refreshBuild() {
		const res = await apiClient.getBuild(build.id);
		if (res.success) {
			build = res.data.build;
		}
	}

	async function loadLog() {
		const url = apiClient.url.getBuildLog(build.id);
		const headers: Record<string, string> = {};
		const token = localStorage.getItem("token");
		if (token) {
			headers.Authorization = `Bearer ${token}`;
		}

		try {
			const res = await fetch(url, { headers });
			if (res.ok) {
				log = await res.text();
				logError = "";
			} else if (res.status === 404) {
				log = "";
				logError = "";
			} else {
				logError = `Could not load log (${res.status})`;
			}
		} catch (err) {
			logError = `Could not load log: ${String(err)}`;
		}
	}

	function stopPolling() {
		if (pollTimer) {
			clearInterval(pollTimer);
			pollTimer = null;
		}
	}

	function startPolling() {
		if (pollTimer) {
			return;
		}

		pollTimer = setInterval(async () => {
			await refreshBuild();
			await loadLog();

			if (build.status !== "queued" && build.status !== "running") {
				stopPolling();
			}
		}, 2000);
	}

	async function connectStream() {
		if (stopped) {
			return;
		}

		const tokenRes = await apiClient.createSseToken();
		if (!tokenRes.success) {
			startPolling();
			return;
		}

		if (stopped) {
			return;
		}

		// The server replays the log from the beginning on each connection.
		log = "";
		logError = "";

		const url = apiClient.url.streamBuildLog(build.id);
		url.searchParams.set("token", tokenRes.data.token);

		const source = new EventSource(url);
		eventSource = source;
		streaming = true;
		streamFailures = 0;
		let ended = false;

		source.onopen = () => {
			streamFailures = 0;
		};

		source.addEventListener("build-status", (event) => {
			const parsed = parseEvent(event);
			if (parsed) {
				build = parsed as unknown as BuildData;
			}
		});

		source.addEventListener("build-log", (event) => {
			const parsed = parseEvent(event);
			if (parsed && typeof parsed.data === "string") {
				log += parsed.data;
			}
		});

		source.addEventListener("build-log-end", (event) => {
			ended = true;
			const parsed = parseEvent(event);

			source.close();
			if (eventSource === source) {
				eventSource = null;
			}
			streaming = false;

			if (parsed) {
				refreshBuild();
			}
		});

		source.onerror = () => {
			source.close();
			if (eventSource === source) {
				eventSource = null;
			}
			streaming = false;

			if (stopped || ended) {
				return;
			}

			streamFailures++;
			if (streamFailures >= 3) {
				startPolling();
				return;
			}

			if (reconnectTimer) {
				clearTimeout(reconnectTimer);
			}

			reconnectTimer = setTimeout(() => {
				reconnectTimer = null;
				connectStream();
			}, 2000);
		};
	}

	async function refresh() {
		refreshing = true;

		await refreshBuild();
		if (!streaming) {
			await loadLog();
		}

		refreshing = false;
	}

	onMount(() => {
		connectStream();

		return () => {
			stopped = true;
			eventSource?.close();
			eventSource = null;
			stopPolling();

			if (reconnectTimer) {
				clearTimeout(reconnectTimer);
			}
		};
	});

	$effect(() => {
		if (logElement && log) {
			logElement.scrollTop = logElement.scrollHeight;
		}
	});

	async function retry() {
		retrying = true;

		const res = await apiClient.retryBuild(build.id);

		retrying = false;

		if (!res.success) {
			return handleApiError(res.error);
		}

		toast.success("Build queued");
		await invalidateAll();
		await goto(`/builds/${res.data.build.id}`);
	}
</script>

<div class="flex flex-col gap-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<Button variant="ghost" size="sm" href={data.project ? `/projects/${data.project.id}` : "/projects"}>
			<ArrowLeft />
			{data.project?.name ?? "Projects"}
		</Button>

		<div class="flex items-center gap-2">
			<Button variant="outline" size="sm" onclick={refresh} disabled={refreshing}>
				<RefreshCw class={refreshing ? "animate-spin" : ""} />
				Refresh
			</Button>

			{#if isAdmin && !isActive}
				<Button size="sm" onclick={retry} disabled={retrying}>
					<RotateCcw />
					Retry
					{#if retrying}
						<Spinner class="h-4 w-4" />
					{/if}
				</Button>
			{/if}
		</div>
	</div>

	<HeroCard class="section-home">
		<div class="flex flex-wrap items-start justify-between gap-4">
			<div class="flex min-w-0 items-center gap-4">
				<HeroIcon><Hammer /></HeroIcon>
				<div class="flex min-w-0 flex-col gap-1">
					<div class="flex flex-wrap items-center gap-2">
						<h1 class="truncate font-mono text-xl font-bold sm:text-2xl">
							build:{build.imageTag}
						</h1>
						<Badge variant={statusVariant(build.status)}>
							{build.status}
						</Badge>
						{#if build.promotedLatest}
							<Badge variant="secondary">latest</Badge>
						{/if}
					</div>
					<p class="text-sm text-muted-foreground">
						{build.refType} <span class="font-mono">{build.refName}</span>
						&middot; <span class="font-mono">{build.commitSha.slice(0, 12)}</span>
						&middot; {build.triggerType}
					</p>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-2 text-xs text-muted-foreground sm:grid-cols-2">
				<div class="flex flex-col">
					<span>Created</span>
					<span>{new Date(build.created).toLocaleString()}</span>
				</div>
				<div class="flex flex-col">
					<span>Started</span>
					<span>
						{build.startedAt
							? new Date(build.startedAt).toLocaleString()
							: "—"}
					</span>
				</div>
				<div class="flex flex-col">
					<span>Finished</span>
					<span>
						{build.finishedAt
							? new Date(build.finishedAt).toLocaleString()
							: "—"}
					</span>
				</div>
				<div class="flex flex-col">
					<span>Version</span>
					<span class="font-mono">{build.version || "—"}</span>
				</div>
			</div>
		</div>

		{#if build.imageRef}
			<div class="border-t border-border/40 pt-3 text-xs">
				<div class="flex flex-wrap items-center gap-2">
					<span class="text-muted-foreground">Image</span>
					<span class="font-mono">{build.imageRef}</span>
				</div>
				{#if build.imageDigest}
					<div class="mt-1 flex flex-wrap items-center gap-2">
						<span class="text-muted-foreground">Digest</span>
						<span class="truncate font-mono">{build.imageDigest}</span>
					</div>
				{/if}
			</div>
		{/if}
	</HeroCard>

	{#if build.error}
		<div class="rounded-lg border border-destructive/40 bg-destructive/5 p-4">
			<p class="text-sm font-medium text-destructive">Build failed</p>
			<pre class="mt-2 overflow-x-auto text-xs whitespace-pre-wrap text-muted-foreground">{build.error}</pre>
		</div>
	{/if}

	<section>
		<SectionHeader>
			<FileText />
			Log
			{#snippet actions()}
				{#if isActive}
					<span class="flex items-center gap-2 text-xs text-muted-foreground">
						<Spinner class="h-3 w-3" />
						Live
					</span>
				{/if}
			{/snippet}
		</SectionHeader>

		<Spacer />

		<div class="rounded-lg border bg-black/90 p-4">
			{#if logError}
				<p class="text-sm text-destructive">{logError}</p>
			{:else if log}
				<pre
					bind:this={logElement}
					class="max-h-[70vh] overflow-auto font-mono text-xs whitespace-pre-wrap text-zinc-200">{log}</pre>
			{:else}
				<div class="flex items-center gap-2 text-sm text-muted-foreground">
					{#if isActive}
						<Spinner class="h-4 w-4" />
					{/if}
					<p>
						{isActive
							? "Waiting for the build to write a log..."
							: "No log output."}
					</p>
				</div>
			{/if}
		</div>
	</section>
</div>
