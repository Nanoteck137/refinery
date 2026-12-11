<script lang="ts">
	import { cn } from "$lib/utils";
	import { FolderGit } from "@lucide/svelte";

	let {
		src,
		size = "md",
		class: className = "",
	}: {
		src?: string | null;
		size?: "xs" | "sm" | "md" | "lg";
		class?: string;
	} = $props();

	const sizes = {
		xs: { box: "size-6", icon: 13, rounded: "rounded" },
		sm: { box: "size-8", icon: 15, rounded: "rounded-md" },
		md: { box: "size-9", icon: 18, rounded: "rounded-md" },
		lg: { box: "size-14", icon: 24, rounded: "rounded-xl" },
	};

	const current = $derived(sizes[size]);
</script>

<div
	class={cn(
		"flex shrink-0 items-center justify-center overflow-hidden border bg-muted",
		current.box,
		current.rounded,
		className,
	)}
>
	{#if src}
		<img src={src} alt="" class="size-full object-cover" loading="lazy" />
	{:else}
		<FolderGit size={current.icon} class="text-muted-foreground" />
	{/if}
</div>
