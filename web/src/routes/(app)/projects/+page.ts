import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent, depends }) => {
	depends("data:projects");
	depends("data:registries");

	const data = await parent();

	const [projects, registries] = await Promise.all([
		data.apiClient.getProjects(),
		data.apiClient.getRegistries(),
	]);

	if (!projects.success) {
		throw error(projects.error.code, {
			message: projects.error.message,
			type: projects.error.type,
		});
	}

	const registryMap = new Map<string, { name: string; basePath: string }>();
	if (registries.success) {
		for (const registry of registries.data.registries) {
			registryMap.set(registry.id, {
				name: registry.name,
				basePath: registry.basePath,
			});
		}
	}

	return {
		...data,
		projects: projects.data.projects.map((project) => {
			const registry = registryMap.get(project.registryId);

			return {
				...project,
				registryName: registry?.name ?? "",
				fullImage: registry
					? `${registry.basePath}/${project.image.replace(/^\/+/, "")}`
					: project.image,
			};
		}),
	};
};
