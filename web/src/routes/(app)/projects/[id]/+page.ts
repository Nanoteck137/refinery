import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent, params, depends }) => {
	depends("data:builds");
	depends("data:projects");
	depends("data:registries");
	depends("data:webhook-targets");

	const data = await parent();

	const [project, builds, registries, targets, projectTargets] =
		await Promise.all([
			data.apiClient.getProject(params.id),
			data.apiClient.getProjectBuilds(params.id, {
				query: { limit: "25" },
			}),
			data.apiClient.getRegistries(),
			data.apiClient.getWebhookTargets(),
			data.apiClient.getProjectWebhookTargets(params.id),
		]);

	if (!project.success) {
		throw error(project.error.code, {
			message: project.error.message,
			type: project.error.type,
		});
	}

	const tagsResult = await data.apiClient.getForgejoTags(
		project.data.project.repoOwner,
		project.data.project.repoName,
	);

	return {
		...data,
		project: project.data.project,
		builds: builds.success ? builds.data.builds : [],
		registries: registries.success ? registries.data.registries : [],
		webhookTargets: targets.success ? targets.data.targets : [],
		webhookTargetIds: projectTargets.success
			? projectTargets.data.targetIds
			: [],
		tags: tagsResult.success ? tagsResult.data.tags : [],
		tagsError: tagsResult.success ? "" : tagsResult.error.message,
	};
};
