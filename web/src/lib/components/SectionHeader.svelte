<script lang="ts">
	import type { Snippet } from "svelte";
	import { ChevronRight } from "@lucide/svelte";

	let {
		children,
		count,
		viewAllHref,
		actions,
	}: {
		children: Snippet;
		count?: number;
		viewAllHref?: string;
		actions?: Snippet;
	} = $props();
</script>

<div class="flex flex-wrap items-center justify-between gap-2">
	<div class="flex items-center gap-2">
		<span
			class="h-5 w-1 shrink-0 rounded-full bg-linear-to-b from-section-gradiant-1 via-section-gradiant-2 to-section-gradiant-3"
			aria-hidden="true"
		></span>
		<h2
			class="flex items-baseline gap-2 text-lg font-bold [&_svg]:mr-1.5 [&_svg]:inline [&_svg]:shrink-0 [&_svg]:align-[-0.125em] [&_svg]:text-primary [&_svg:not([class*='size-'])]:size-4"
		>
			{@render children()}
		</h2>
		{#if count !== undefined}
			<span class="text-sm text-muted-foreground">{count}</span>
		{/if}
	</div>
	{#if actions}
		<div class="flex items-center gap-2">
			{@render actions()}
		</div>
	{:else if viewAllHref}
		<a
			href={viewAllHref}
			class="flex items-center gap-0.5 text-sm font-medium text-primary hover:underline"
		>
			View all
			<ChevronRight class="h-4 w-4" />
		</a>
	{/if}
</div>
