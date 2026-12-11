import type { PageLoad } from "./$types";
import { isRoleAdmin } from "$lib/utils";

export const load: PageLoad = async ({ parent, depends }) => {
	depends("data:builds");
	depends("data:projects");
	depends("data:registries");

	const data = await parent();

	const systemInfo = await data.apiClient.getSystemInfo();

	let stats: Awaited<ReturnType<typeof data.apiClient.getSystemStats>> | null =
		null;

	if (data.user && isRoleAdmin(data.user.role)) {
		stats = await data.apiClient.getSystemStats();
	}

	const [projects, registries] = await Promise.all([
		data.apiClient.getProjects(),
		data.apiClient.getRegistries(),
	]);

	const registryMap = new Map<string, { name: string; basePath: string }>();
	if (registries.success) {
		for (const registry of registries.data.registries) {
			registryMap.set(registry.id, {
				name: registry.name,
				basePath: registry.basePath,
			});
		}
	}

	const projectItems = projects.success
		? projects.data.projects.map((project) => {
				const registry = registryMap.get(project.registryId);

				return {
					...project,
					registryName: registry?.name ?? "",
					fullImage: registry
						? `${registry.basePath}/${project.image.replace(/^\/+/, "")}`
						: project.image,
				};
			})
		: [];

	return {
		...data,
		systemInfo: systemInfo.success ? systemInfo.data : null,
		stats: stats?.success ? stats.data : null,
		projects: projectItems,
	};
};
