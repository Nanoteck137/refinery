<script lang="ts">
	import { invalidateAll } from "$app/navigation";
	import { getApiClient, handleApiError, setApiClientAuth } from "$lib";
	import type { AuthQuickConnectInitiate } from "$lib/api/types";
	import { Button } from "$lib/components/ui";
	import { Hammer, LogIn, QrCode, RefreshCw } from "@lucide/svelte";
	import { toast } from "svelte-sonner";

	const { data } = $props();
	const apiClient = getApiClient();

	type LoginResult =
		{ isSuccess: true; token: string } | { isSuccess: false; message: string };

	async function loginWithProvider(providerId: string): Promise<LoginResult> {
		const res = await apiClient.authProviderInitiate({ providerId });
		if (!res.success) {
			handleApiError(res.error);
			return {
				isSuccess: false,
				message: `failed to initiate auth: ${res.error.message}`,
			};
		}

		const { requestId, challenge, expiresAt, authUrl } = res.data;

		const win = window.open(authUrl, "auth_window", "width=500,height=600");

		return new Promise<LoginResult>((resolve) => {
			const expiresAtDate = new Date(expiresAt);

			const pollInterval = setInterval(async () => {
				try {
					if (new Date() > expiresAtDate) {
						clearInterval(pollInterval);
						win?.close();
						resolve({ isSuccess: false, message: "authentication timeout" });
						return;
					}

					const res = await apiClient.authGetProviderStatus({
						requestId,
						challenge,
					});
					if (!res.success) {
						clearInterval(pollInterval);
						resolve({
							isSuccess: false,
							message: `authentication polling failed: ${res.error.message}`,
						});
						return;
					}

					if (res.data.status === "completed") {
						clearInterval(pollInterval);

						const res = await apiClient.authFinishProvider({
							requestId,
							challenge,
						});
						if (!res.success) {
							resolve({
								isSuccess: false,
								message: `authentication failed: ${res.error.message}`,
							});
							return;
						}

						win?.close();
						resolve({ isSuccess: true, token: res.data.token });
					} else if (
						res.data.status === "failed" ||
						res.data.status === "expired"
					) {
						clearInterval(pollInterval);
						win?.close();
						resolve({
							isSuccess: false,
							message: "authentication session ended",
						});
					}
				} catch (error) {
					clearInterval(pollInterval);
					console.error("auth catch error", error);
					resolve({
						isSuccess: false,
						message: "authentication failed for unknown reason",
					});
				}
			}, 2000);
		});
	}

	function finishLogin(token: string) {
		localStorage.setItem("token", token);
		setApiClientAuth(apiClient, token);
		invalidateAll();
	}

	let quickAuth = $state<AuthQuickConnectInitiate | null>(null);

	async function initiateQuickCode() {
		const res = await apiClient.authQuickConnectInitiate();
		if (!res.success) {
			handleApiError(res.error);
			return;
		}

		quickAuth = res.data;
	}

	function resetQuickCode() {
		quickAuth = null;
	}

	$effect(() => {
		if (!quickAuth) return;

		const expiresAtDate = new Date(quickAuth.expiresAt);

		const pollInterval = setInterval(async () => {
			try {
				if (new Date() > expiresAtDate) {
					clearInterval(pollInterval);
					quickAuth = null;
					return;
				}

				if (!quickAuth) return;

				const res = await apiClient.authGetQuickConnectStatus({
					code: quickAuth.code,
					challenge: quickAuth.challenge,
				});
				if (!res.success) {
					clearInterval(pollInterval);
					return handleApiError(res.error);
				}

				if (res.data.status === "completed") {
					const res = await apiClient.authFinishQuickConnect({
						code: quickAuth.code,
						challenge: quickAuth.challenge,
					});
					if (!res.success) {
						clearInterval(pollInterval);
						quickAuth = null;
						return handleApiError(res.error);
					}

					clearInterval(pollInterval);
					finishLogin(res.data.token);
				} else if (res.data.status === "expired") {
					clearInterval(pollInterval);
					quickAuth = null;
				}
			} catch (error) {
				clearInterval(pollInterval);
				console.error("quick auth catch error", error);
			}
		}, 2000);

		return () => {
			clearInterval(pollInterval);
		};
	});
</script>

<svelte:head>
	<title>Login - Refinery</title>
</svelte:head>

<div
	class="mx-auto mt-10 flex w-full max-w-md flex-col items-center gap-6 p-4"
>
	<div class="flex flex-col items-center gap-3">
		<div
			class="flex h-20 w-20 items-center justify-center rounded-2xl bg-linear-to-tr from-logo-1 via-logo-2 to-logo-3 shadow-lg"
		>
			<Hammer class="size-10 text-white" />
		</div>
		<h1
			class="bg-linear-to-tr from-logo-1 via-logo-2 to-logo-3 bg-clip-text text-4xl font-bold text-transparent"
		>
			Refinery
		</h1>
		<p class="text-sm text-muted-foreground">
			Automated Nix builds and Docker publishing
		</p>
	</div>

	{#if data.providers.length === 0}
		<p class="text-center text-sm text-muted-foreground">
			No OIDC providers are configured. Add one to <code>config.toml</code>
			before signing in.
		</p>
	{:else}
		<div class="flex w-full flex-col gap-2">
			{#each data.providers as provider (provider.id)}
				<Button
					variant="outline"
					class="h-12 w-full justify-start gap-3 px-4 text-base"
					onclick={async () => {
						const res = await loginWithProvider(provider.id);
						if (!res.isSuccess) {
							toast.error(`Login failed: ${res.message}`);
							return;
						}

						finishLogin(res.token);
					}}
				>
					<LogIn size={18} />
					Sign in with {provider.displayName}
				</Button>
			{/each}
		</div>
	{/if}

	<div class="flex w-full items-center gap-3">
		<div class="h-px flex-1 bg-border"></div>
		<span class="text-xs text-muted-foreground">or</span>
		<div class="h-px flex-1 bg-border"></div>
	</div>

	{#if quickAuth}
		<div class="flex flex-col items-center gap-4">
			<div
				class="flex flex-col items-center gap-2 rounded-lg border bg-card px-8 py-6"
			>
				<QrCode size={20} class="text-muted-foreground" />
				<p class="text-xs text-muted-foreground">
					Enter this code on another device
				</p>
				<p class="text-4xl font-bold tracking-widest">{quickAuth.code}</p>
			</div>
			<div class="flex items-center gap-2">
				<RefreshCw size={14} class="animate-spin text-muted-foreground" />
				<p class="text-xs text-muted-foreground">Waiting for approval...</p>
			</div>
			<Button variant="ghost" size="sm" onclick={resetQuickCode}>
				Cancel
			</Button>
		</div>
	{:else}
		<Button variant="ghost" onclick={initiateQuickCode}>
			<QrCode size={16} />
			Login with Quick Code
		</Button>
	{/if}
</div>
