"use server";

import { redirect } from "next/navigation";
import { apiPost, type Project } from "@/lib/api";

export type CreateProjectState = {
  error?: string;
  fields?: { name?: string; url?: string };
  values?: { name: string; url: string };
};

export async function createProject(
  _prev: CreateProjectState,
  formData: FormData,
): Promise<CreateProjectState> {
  const name = String(formData.get("name") ?? "").trim();
  const url = String(formData.get("url") ?? "").trim();
  const values = { name, url };
  const fields: CreateProjectState["fields"] = {};

  if (!name) fields.name = "required";
  else if (name.length > 80) fields.name = "at most 80 characters";

  if (!url) fields.url = "required";
  else {
    try {
      const parsed = new URL(url);
      if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
        fields.url = "must be an http or https URL";
      }
    } catch {
      fields.url = "must be an absolute http or https URL";
    }
  }

  if (fields.name || fields.url) {
    return { fields, values, error: "Fix the highlighted fields." };
  }

  const res = await apiPost<Project>("/v1/projects", {
    name,
    bot_config: { type: "http", url },
  });

  if (!res.ok) {
    const mapped: CreateProjectState["fields"] = {};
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
