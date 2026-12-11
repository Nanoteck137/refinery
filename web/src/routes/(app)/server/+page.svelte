<script lang="ts">
	import { PUBLIC_COMMIT, PUBLIC_VERSION } from "$env/static/public";
	import { Database, Hammer, Info, ListChecks, Users } from "@lucide/svelte";
	import SectionHeader from "$lib/components/SectionHeader.svelte";
	import Spacer from "$lib/components/Spacer.svelte";

	const { data } = $props();

	const statTiles = $derived([
		{ icon: Users, label: "Users", value: data.serverStats.users },
		{
			icon: Hammer,
			label: "Projects",
			value: data.serverStats.projects,
		},
		{
			icon: Hammer,
			label: "Builds",
			value: data.serverStats.builds,
		},
		{
			icon: Database,
			label: "Registries",
			value: data.serverStats.registries,
		},
		{
			icon: ListChecks,
			label: "Jobs pending",
			value: data.serverStats.jobsPending,
		},
		{
			icon: ListChecks,
			label: "Jobs running",
			value: data.serverStats.jobsRunning,
		},
		{
			icon: ListChecks,
			label: "Jobs failed",
			value: data.serverStats.jobsFailed,
		},
	]);

	function formatUptime(ms: number) {
		const s = Math.floor(ms / 1000);
		const d = Math.floor(s / 86400);
		const h = Math.floor((s % 86400) / 3600);
		const m = Math.floor((s % 3600) / 60);

		if (d > 0) return `${d}d ${h}h`;
		if (h > 0) return `${h}h ${m}m`;
		return `${m}m`;
	}

	function formatBytes(bytes: number) {
		if (bytes <= 0) return "0 B";

		const units = ["B", "kB", "MB", "GB", "TB"];
		const i = Math.min(
			Math.floor(Math.log(bytes) / Math.log(1024)),
			units.length - 1,
		);
		return `${(bytes / 1024 ** i).toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
	}

	const uptime = $derived(formatUptime(Date.now() - data.systemInfo.startedAt));
	const startedAt = $derived(new Date(data.systemInfo.startedAt));

	const overview = $derived([
		{ label: "Server version", value: data.systemInfo.version, mono: true },
		{ label: "Commit", value: data.systemInfo.commit, mono: true },
		{ label: "Uptime", value: uptime },
		{ label: "Started", value: startedAt.toLocaleString() },
		{ label: "Client version", value: `v${PUBLIC_VERSION}`, mono: true },
		{ label: "Client commit", value: PUBLIC_COMMIT, mono: true },
		{ label: "Data directory", value: data.serverStats.dataDir, mono: true },
		{
			label: "Database file",
			value: data.serverStats.databaseFile,
			mono: true,
		},
		{
			label: "Database size",
			value: formatBytes(data.serverStats.databaseSize),
		},
	]);
</script>

<div class="flex flex-col gap-4">
	<section>
		<SectionHeader>
			<Info />
			Overview
		</SectionHeader>

		<Spacer />

		<div class="rounded-lg border bg-card p-4">
			<div class="grid grid-cols-1 gap-x-8 gap-y-4 sm:grid-cols-2">
				{#each overview as item (item.label)}
					<div class="flex items-center justify-between gap-4">
						<span class="text-sm text-muted-foreground">{item.label}</span>
						<span class="text-sm font-medium {item.mono ? 'font-mono' : ''}">
							{item.value}
						</span>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<section>
		<SectionHeader>
			<Database />
			Stats
		</SectionHeader>

		<Spacer />

		<div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4">
			{#each statTiles as tile (tile.label)}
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
</div>
