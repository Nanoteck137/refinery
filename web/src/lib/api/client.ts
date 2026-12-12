import { z } from "zod";
import * as api from "./types";
import { BaseApiClient, createUrl, type ExtraOptions } from "./base-client";


export class ApiClient extends BaseApiClient {
  url: ClientUrls;

  constructor(baseUrl: string) {
    super(baseUrl);
    this.url = new ClientUrls(baseUrl);
  }
  
  
  authClaimQuickConnectCode(body: api.AuthClaimQuickConnectCodeBody, options?: ExtraOptions) {
    return this.request("/api/v1/auth/quick-connect/claim", "POST", z.undefined().optional(), z.any().optional(), body, options)
  }
  
  authFinishProvider(body: api.AuthFinishProviderBody, options?: ExtraOptions) {
    return this.request("/api/v1/auth/providers/finish", "POST", api.AuthFinishProvider, z.any().optional(), body, options)
  }
  
  authFinishQuickConnect(body: api.AuthFinishQuickConnectBody, options?: ExtraOptions) {
    return this.request("/api/v1/auth/quick-connect/finish", "POST", api.AuthFinishQuickConnect, z.any().optional(), body, options)
  }
  
  authGetProviderStatus(body: api.AuthGetProviderStatusBody, options?: ExtraOptions) {
    return this.request("/api/v1/auth/provider/status", "POST", api.AuthGetProviderStatus, z.any().optional(), body, options)
  }
  
  authGetProviders(options?: ExtraOptions) {
    return this.request("/api/v1/auth/providers", "GET", api.GetAuthProviders, z.any().optional(), undefined, options)
  }
  
  authGetQuickConnectStatus(body: api.AuthGetQuickConnectStatusBody, options?: ExtraOptions) {
    return this.request("/api/v1/auth/quick-connect/status", "POST", api.AuthGetQuickConnectStatus, z.any().optional(), body, options)
  }
  
  authProviderInitiate(body: api.AuthInitiateBody, options?: ExtraOptions) {
    return this.request("/api/v1/auth/providers/initiate", "POST", api.AuthInitiate, z.any().optional(), body, options)
  }
  
  authQuickConnectInitiate(options?: ExtraOptions) {
    return this.request("/api/v1/auth/quick-connect/initiate", "POST", api.AuthQuickConnectInitiate, z.any().optional(), undefined, options)
  }
  
  createApiToken(body: api.CreateApiTokenBody, options?: ExtraOptions) {
    return this.request("/api/v1/me/apitokens", "POST", api.CreateApiToken, z.any().optional(), body, options)
  }
  
  createBuild(projectId: string, body: api.CreateBuildBody, options?: ExtraOptions) {
    return this.request(`/api/v1/projects/${projectId}/builds`, "POST", api.GetBuild, z.any().optional(), body, options)
  }
  
  createProject(body: api.CreateProjectBody, options?: ExtraOptions) {
    return this.request("/api/v1/projects", "POST", api.GetProject, z.any().optional(), body, options)
  }
  
  createRegistry(body: api.CreateRegistryBody, options?: ExtraOptions) {
    return this.request("/api/v1/registries", "POST", api.GetRegistry, z.any().optional(), body, options)
  }
  
  createSseToken(options?: ExtraOptions) {
    return this.request("/api/v1/system/sse/token", "POST", api.CreateSSEToken, z.any().optional(), undefined, options)
  }
  
  createWebhookTarget(body: api.CreateWebhookTargetBody, options?: ExtraOptions) {
    return this.request("/api/v1/webhook-targets", "POST", api.GetWebhookTarget, z.any().optional(), body, options)
  }
  
  deleteApiToken(tokenId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/me/apitokens/${tokenId}`, "DELETE", z.undefined().optional(), z.any().optional(), undefined, options)
  }
  
  deleteProject(projectId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/projects/${projectId}`, "DELETE", z.undefined().optional(), z.any().optional(), undefined, options)
  }
  
  deleteRegistry(registryId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/registries/${registryId}`, "DELETE", z.undefined().optional(), z.any().optional(), undefined, options)
  }
  
  deleteWebhookTarget(targetId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/webhook-targets/${targetId}`, "DELETE", z.undefined().optional(), z.any().optional(), undefined, options)
  }
  
  forgejoWebhook(options?: ExtraOptions) {
    return this.request("/api/v1/webhooks/forgejo", "POST", api.ForgejoWebhookResponse, z.any().optional(), undefined, options)
  }
  
  getActivity(options?: ExtraOptions) {
    return this.request("/api/v1/activity", "GET", api.GetActivity, z.any().optional(), undefined, options)
  }
  
  getApiTokens(options?: ExtraOptions) {
    return this.request("/api/v1/me/apitokens", "GET", api.GetApiTokens, z.any().optional(), undefined, options)
  }
  
  getBuild(buildId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/builds/${buildId}`, "GET", api.GetBuild, z.any().optional(), undefined, options)
  }
  
  
  getBuilds(options?: ExtraOptions) {
    return this.request("/api/v1/builds", "GET", api.GetBuilds, z.any().optional(), undefined, options)
  }
  
  getForgejoBranches(owner: string, repo: string, options?: ExtraOptions) {
    return this.request(`/api/v1/forgejo/repositories/${owner}/${repo}/branches`, "GET", api.GetForgejoBranches, z.any().optional(), undefined, options)
  }
  
  getForgejoRepositories(options?: ExtraOptions) {
    return this.request("/api/v1/forgejo/repositories", "GET", api.GetForgejoRepositories, z.any().optional(), undefined, options)
  }
  
  getForgejoTags(owner: string, repo: string, options?: ExtraOptions) {
    return this.request(`/api/v1/forgejo/repositories/${owner}/${repo}/tags`, "GET", api.GetForgejoTags, z.any().optional(), undefined, options)
  }
  
  getJobs(options?: ExtraOptions) {
    return this.request("/api/v1/system/jobs", "GET", api.GetJobsResponse, z.any().optional(), undefined, options)
  }
  
  getMe(options?: ExtraOptions) {
    return this.request("/api/v1/auth/me", "GET", api.GetMe, z.any().optional(), undefined, options)
  }
  
  getNotifications(options?: ExtraOptions) {
    return this.request("/api/v1/notifications", "GET", api.GetNotificationsResponse, z.any().optional(), undefined, options)
  }
  
  getProject(projectId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/projects/${projectId}`, "GET", api.GetProject, z.any().optional(), undefined, options)
  }
  
  getProjectBuilds(projectId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/projects/${projectId}/builds`, "GET", api.GetBuilds, z.any().optional(), undefined, options)
  }
  
  getProjectWebhookTargets(projectId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/projects/${projectId}/webhook-targets`, "GET", api.GetProjectWebhookTargets, z.any().optional(), undefined, options)
  }
  
  getProjects(options?: ExtraOptions) {
    return this.request("/api/v1/projects", "GET", api.GetProjects, z.any().optional(), undefined, options)
  }
  
  getRegistries(options?: ExtraOptions) {
    return this.request("/api/v1/registries", "GET", api.GetRegistries, z.any().optional(), undefined, options)
  }
  
  getRegistry(registryId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/registries/${registryId}`, "GET", api.GetRegistry, z.any().optional(), undefined, options)
  }
  
  getSystemInfo(options?: ExtraOptions) {
    return this.request("/api/v1/system/info", "GET", api.GetSystemInfo, z.any().optional(), undefined, options)
  }
  
  getSystemStats(options?: ExtraOptions) {
    return this.request("/api/v1/system/stats", "GET", api.GetSystemStats, z.any().optional(), undefined, options)
  }
  
  getUser(userId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/users/${userId}`, "GET", api.GetUser, z.any().optional(), undefined, options)
  }
  
  getWebhookTarget(targetId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/webhook-targets/${targetId}`, "GET", api.GetWebhookTarget, z.any().optional(), undefined, options)
  }
  
  getWebhookTargets(options?: ExtraOptions) {
    return this.request("/api/v1/webhook-targets", "GET", api.GetWebhookTargets, z.any().optional(), undefined, options)
  }
  
  markAllNotificationsRead(options?: ExtraOptions) {
    return this.request("/api/v1/notifications/read-all", "POST", api.NotificationReadResponse, z.any().optional(), undefined, options)
  }
  
  markNotificationRead(notificationId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/notifications/${notificationId}/read`, "POST", api.NotificationReadResponse, z.any().optional(), undefined, options)
  }
  
  refreshProjectMetadata(projectId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/projects/${projectId}/refresh-metadata`, "POST", api.GetProject, z.any().optional(), undefined, options)
  }
  
  refreshProjectWebhookSecret(projectId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/projects/${projectId}/webhook-secret/refresh`, "POST", api.GetProject, z.any().optional(), undefined, options)
  }
  
  retryBuild(buildId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/builds/${buildId}/retry`, "POST", api.GetBuild, z.any().optional(), undefined, options)
  }
  
  runTask(taskName: string, options?: ExtraOptions) {
    return this.request(`/api/v1/system/task/${taskName}`, "POST", z.undefined().optional(), z.any().optional(), undefined, options)
  }
  
  
  
  testWebhookTarget(targetId: string, options?: ExtraOptions) {
    return this.request(`/api/v1/webhook-targets/${targetId}/test`, "POST", api.TestWebhookTarget, z.any().optional(), undefined, options)
  }
  
  updateMe(body: api.UpdateMeBody, options?: ExtraOptions) {
    return this.request("/api/v1/me", "PATCH", z.undefined().optional(), z.any().optional(), body, options)
  }
  
  updateProject(projectId: string, body: api.UpdateProjectBody, options?: ExtraOptions) {
    return this.request(`/api/v1/projects/${projectId}`, "PATCH", api.GetProject, z.any().optional(), body, options)
  }
  
  updateProjectWebhookTargets(projectId: string, body: api.UpdateProjectWebhookTargetsBody, options?: ExtraOptions) {
    return this.request(`/api/v1/projects/${projectId}/webhook-targets`, "PUT", api.GetProjectWebhookTargets, z.any().optional(), body, options)
  }
  
  updateRegistry(registryId: string, body: api.UpdateRegistryBody, options?: ExtraOptions) {
    return this.request(`/api/v1/registries/${registryId}`, "PATCH", api.GetRegistry, z.any().optional(), body, options)
  }
  
  updateWebhookTarget(targetId: string, body: api.UpdateWebhookTargetBody, options?: ExtraOptions) {
    return this.request(`/api/v1/webhook-targets/${targetId}`, "PATCH", api.GetWebhookTarget, z.any().optional(), body, options)
  }
}

export class ClientUrls {
  baseUrl: string;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
  }
  
  authCallback() {
    return createUrl(this.baseUrl, "/api/v1/auth/providers/callback")
  }
  
  authClaimQuickConnectCode() {
    return createUrl(this.baseUrl, "/api/v1/auth/quick-connect/claim")
  }
  
  authFinishProvider() {
    return createUrl(this.baseUrl, "/api/v1/auth/providers/finish")
  }
  
  authFinishQuickConnect() {
    return createUrl(this.baseUrl, "/api/v1/auth/quick-connect/finish")
  }
  
  authGetProviderStatus() {
    return createUrl(this.baseUrl, "/api/v1/auth/provider/status")
  }
  
  authGetProviders() {
    return createUrl(this.baseUrl, "/api/v1/auth/providers")
  }
  
  authGetQuickConnectStatus() {
    return createUrl(this.baseUrl, "/api/v1/auth/quick-connect/status")
  }
  
  authProviderInitiate() {
    return createUrl(this.baseUrl, "/api/v1/auth/providers/initiate")
  }
  
  authQuickConnectInitiate() {
    return createUrl(this.baseUrl, "/api/v1/auth/quick-connect/initiate")
  }
  
  createApiToken() {
    return createUrl(this.baseUrl, "/api/v1/me/apitokens")
  }
  
  createBuild(projectId: string) {
    return createUrl(this.baseUrl, `/api/v1/projects/${projectId}/builds`)
  }
  
  createProject() {
    return createUrl(this.baseUrl, "/api/v1/projects")
  }
  
  createRegistry() {
    return createUrl(this.baseUrl, "/api/v1/registries")
  }
  
  createSseToken() {
    return createUrl(this.baseUrl, "/api/v1/system/sse/token")
  }
  
  createWebhookTarget() {
    return createUrl(this.baseUrl, "/api/v1/webhook-targets")
  }
  
  deleteApiToken(tokenId: string) {
    return createUrl(this.baseUrl, `/api/v1/me/apitokens/${tokenId}`)
  }
  
  deleteProject(projectId: string) {
    return createUrl(this.baseUrl, `/api/v1/projects/${projectId}`)
  }
  
  deleteRegistry(registryId: string) {
    return createUrl(this.baseUrl, `/api/v1/registries/${registryId}`)
  }
  
  deleteWebhookTarget(targetId: string) {
    return createUrl(this.baseUrl, `/api/v1/webhook-targets/${targetId}`)
  }
  
  forgejoWebhook() {
    return createUrl(this.baseUrl, "/api/v1/webhooks/forgejo")
  }
  
  getActivity() {
    return createUrl(this.baseUrl, "/api/v1/activity")
  }
  
  getApiTokens() {
    return createUrl(this.baseUrl, "/api/v1/me/apitokens")
  }
  
  getBuild(buildId: string) {
    return createUrl(this.baseUrl, `/api/v1/builds/${buildId}`)
  }
  
  getBuildLog(buildId: string) {
    return createUrl(this.baseUrl, `/api/v1/builds/${buildId}/log`)
  }
  
  getBuilds() {
    return createUrl(this.baseUrl, "/api/v1/builds")
  }
  
  getForgejoBranches(owner: string, repo: string) {
    return createUrl(this.baseUrl, `/api/v1/forgejo/repositories/${owner}/${repo}/branches`)
  }
  
  getForgejoRepositories() {
    return createUrl(this.baseUrl, "/api/v1/forgejo/repositories")
  }
  
  getForgejoTags(owner: string, repo: string) {
    return createUrl(this.baseUrl, `/api/v1/forgejo/repositories/${owner}/${repo}/tags`)
  }
  
  getJobs() {
    return createUrl(this.baseUrl, "/api/v1/system/jobs")
  }
  
  getMe() {
    return createUrl(this.baseUrl, "/api/v1/auth/me")
  }
  
  getNotifications() {
    return createUrl(this.baseUrl, "/api/v1/notifications")
  }
  
  getProject(projectId: string) {
    return createUrl(this.baseUrl, `/api/v1/projects/${projectId}`)
  }
  
  getProjectBuilds(projectId: string) {
    return createUrl(this.baseUrl, `/api/v1/projects/${projectId}/builds`)
  }
  
  getProjectWebhookTargets(projectId: string) {
    return createUrl(this.baseUrl, `/api/v1/projects/${projectId}/webhook-targets`)
  }
  
  getProjects() {
    return createUrl(this.baseUrl, "/api/v1/projects")
  }
  
  getRegistries() {
    return createUrl(this.baseUrl, "/api/v1/registries")
  }
  
  getRegistry(registryId: string) {
    return createUrl(this.baseUrl, `/api/v1/registries/${registryId}`)
  }
  
  getSystemInfo() {
    return createUrl(this.baseUrl, "/api/v1/system/info")
  }
  
  getSystemStats() {
    return createUrl(this.baseUrl, "/api/v1/system/stats")
  }
  
  getUser(userId: string) {
    return createUrl(this.baseUrl, `/api/v1/users/${userId}`)
  }
  
  getWebhookTarget(targetId: string) {
    return createUrl(this.baseUrl, `/api/v1/webhook-targets/${targetId}`)
  }
  
  getWebhookTargets() {
    return createUrl(this.baseUrl, "/api/v1/webhook-targets")
  }
  
  markAllNotificationsRead() {
    return createUrl(this.baseUrl, "/api/v1/notifications/read-all")
  }
  
  markNotificationRead(notificationId: string) {
    return createUrl(this.baseUrl, `/api/v1/notifications/${notificationId}/read`)
  }
  
  refreshProjectMetadata(projectId: string) {
    return createUrl(this.baseUrl, `/api/v1/projects/${projectId}/refresh-metadata`)
  }
  
  refreshProjectWebhookSecret(projectId: string) {
    return createUrl(this.baseUrl, `/api/v1/projects/${projectId}/webhook-secret/refresh`)
  }
  
  retryBuild(buildId: string) {
    return createUrl(this.baseUrl, `/api/v1/builds/${buildId}/retry`)
  }
  
  runTask(taskName: string) {
    return createUrl(this.baseUrl, `/api/v1/system/task/${taskName}`)
  }
  
  sseHandler() {
    return createUrl(this.baseUrl, "/api/v1/system/sse")
  }
  
  streamBuildLog(buildId: string) {
    return createUrl(this.baseUrl, `/api/v1/builds/${buildId}/log/stream`)
  }
  
  testWebhookTarget(targetId: string) {
    return createUrl(this.baseUrl, `/api/v1/webhook-targets/${targetId}/test`)
  }
  
  updateMe() {
    return createUrl(this.baseUrl, "/api/v1/me")
  }
  
  updateProject(projectId: string) {
    return createUrl(this.baseUrl, `/api/v1/projects/${projectId}`)
  }
  
  updateProjectWebhookTargets(projectId: string) {
    return createUrl(this.baseUrl, `/api/v1/projects/${projectId}/webhook-targets`)
  }
  
  updateRegistry(registryId: string) {
    return createUrl(this.baseUrl, `/api/v1/registries/${registryId}`)
  }
  
  updateWebhookTarget(targetId: string) {
    return createUrl(this.baseUrl, `/api/v1/webhook-targets/${targetId}`)
  }
}
