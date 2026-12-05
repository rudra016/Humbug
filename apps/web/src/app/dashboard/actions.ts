"use server";

import { redirect } from "next/navigation";
import { revalidatePath } from "next/cache";
import { apiDelete, apiPatch, apiPost, type Project } from "@/lib/api";

export type ProjectFormState = {
  error?: string;
  fields?: { name?: string; url?: string };
  values?: { name: string; url: string };
  done?: boolean;
};

export type CreateProjectState = ProjectFormState;

function validateNameUrl(
  name: string,
  url: string,
  kind: "url" | "command" = "url",
): { name?: string; url?: string } {
  const fields: { name?: string; url?: string } = {};
  if (!name) fields.name = "required";
  else if (name.length > 80) fields.name = "at most 80 characters";

  if (!url) fields.url = "required";
  else if (kind === "url") {
    try {
      const parsed = new URL(url);
      if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
        fields.url = "must be an http or https URL";
      }
    } catch {
      fields.url = "must be an absolute http or https URL";
    }
  }
  return fields;
}

export async function createProject(
  _prev: ProjectFormState,
  formData: FormData,
): Promise<ProjectFormState> {
  const name = String(formData.get("name") ?? "").trim();
  const url = String(formData.get("url") ?? "").trim();
  const values = { name, url };
  const fields = validateNameUrl(name, url);

  if (fields.name || fields.url) {
    return { fields, values, error: "Fix the highlighted fields." };
  }

  const res = await apiPost<Project>("/v1/projects", {
    name,
    bot_config: { type: "http", url },
  });

  if (!res.ok) {
    const mapped: ProjectFormState["fields"] = {};
    if (res.fields?.name) mapped.name = res.fields.name;
    if (res.fields?.bot_config) mapped.url = res.fields.bot_config;
    return {
      error: res.error || "Could not create the project.",
      fields: Object.keys(mapped).length ? mapped : undefined,
      values,
    };
  }

  redirect(`/dashboard/projects/${res.data.slug}`);
}

export async function updateProject(
  _prev: ProjectFormState,
  formData: FormData,
): Promise<ProjectFormState> {
  const slug = String(formData.get("slug") ?? "").trim();
  const name = String(formData.get("name") ?? "").trim();
  const url = String(formData.get("url") ?? "").trim();
  const adapter = String(formData.get("adapter") ?? "http").trim();
  const values = { name, url };

  if (!slug) {
    return { error: "Missing project.", values };
  }

  const fields = validateNameUrl(name, url, adapter === "command" ? "command" : "url");
  if (fields.name || fields.url) {
    return { fields, values, error: "Fix the highlighted fields." };
  }

  const bot_config =
    adapter === "command"
      ? { type: "command" as const, command: url }
      : adapter === "chat_completions"
        ? { type: "chat_completions" as const, url }
        : { type: "http" as const, url };

  const res = await apiPatch<Project>(`/v1/projects/${encodeURIComponent(slug)}`, {
    name,
    bot_config,
  });

  if (!res.ok) {
    const mapped: ProjectFormState["fields"] = {};
    if (res.fields?.name) mapped.name = res.fields.name;
    if (res.fields?.bot_config) mapped.url = res.fields.bot_config;
    return {
      error: res.error || "Could not update the project.",
      fields: Object.keys(mapped).length ? mapped : undefined,
      values,
    };
  }

  revalidatePath("/dashboard");
  revalidatePath(`/dashboard/projects/${slug}`);
  redirect(`/dashboard/projects/${res.data.slug}`);
}

export type DeleteProjectState = {
  error?: string;
  status?: number;
};

export async function deleteProject(
  _prev: DeleteProjectState,
  formData: FormData,
): Promise<DeleteProjectState> {
  const slug = String(formData.get("slug") ?? "").trim();
  if (!slug) return { error: "Missing project." };

  const res = await apiDelete(`/v1/projects/${encodeURIComponent(slug)}`);
  if (!res.ok) {
    return {
      error: res.error || "Could not delete the project.",
      status: res.status,
    };
  }

  revalidatePath("/dashboard");
  redirect("/dashboard");
}
