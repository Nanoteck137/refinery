<script lang="ts">
	import { Activity, Hammer } from "@lucide/svelte";
	import { Badge } from "$lib/components/ui";
	import HeroCard from "$lib/components/HeroCard.svelte";
	import HeroIcon from "$lib/components/HeroIcon.svelte";

	let { data } = $props();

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
</script>

<div class="flex flex-col gap-6">
	<HeroCard class="section-home">
		<div class="flex items-center gap-4">
			<HeroIcon><Hammer /></HeroIcon>
			<div class="flex min-w-0 flex-col">
				<h1 class="text-2xl font-bold">Builds</h1>
				<p class="text-sm text-muted-foreground">
					{data.builds.length} recent build(s)
				</p>
			</div>
		</div>
	</HeroCard>

	{#if data.builds.length === 0}
		<div class="rounded-lg border border-dashed p-8 text-center">
			<Activity class="mx-auto mb-3 size-8 text-muted-foreground/50" />
			<p class="text-sm text-muted-foreground">
				No builds yet. Open a project and queue a build.
			</p>
		</div>
	{:else}
		<div class="overflow-x-auto rounded-lg border bg-card">
			<table class="w-full text-left text-sm">
				<thead>
					<tr class="text-muted-foreground">
						<th class="px-4 py-3 font-medium">Status</th>
						<th class="px-4 py-3 font-medium">Project</th>
						<th class="px-4 py-3 font-medium">Ref</th>
						<th class="hidden px-4 py-3 font-medium sm:table-cell">
							Version
						</th>
						<th class="hidden px-4 py-3 font-medium md:table-cell">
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
									<Badge variant={statusVariant(build.status)}>
										{build.status}
									</Badge>
								</a>
							</td>
							<td class="px-4 py-3">
								<a
									href={`/projects/${build.projectId}`}
									class="hover:underline"
								>
									{build.projectName}
								</a>
							</td>
							<td class="px-4 py-3 font-mono text-xs">
								<a href={`/builds/${build.id}`} class="hover:underline">
									{build.refType}:{build.refName}
								</a>
							</td>
							<td class="hidden px-4 py-3 font-mono text-xs sm:table-cell">
								{build.version || "—"}
							</td>
							<td class="hidden px-4 py-3 text-xs md:table-cell">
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
</div>
