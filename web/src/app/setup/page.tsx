"use client";

import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { setup } from "@/lib/api";
import { AuthCard } from "@/components/auth/auth-card";
import { FormField } from "@/components/auth/form-field";
import { Button } from "@/components/ui/button";

export default function SetupPage() {
  const router = useRouter();
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const submit = async (event: FormEvent<HTMLFormElement>) => { event.preventDefault(); setLoading(true); setError(""); const form = new FormData(event.currentTarget); const password = String(form.get("password")); if (password !== String(form.get("confirmPassword"))) { setError("Passwords do not match"); setLoading(false); return; } try { await setup({ setupToken: String(form.get("setupToken")), displayName: String(form.get("displayName")), username: String(form.get("username")), password }); router.replace("/"); } catch (caught) { setError(caught instanceof Error ? caught.message : String(caught)); } finally { setLoading(false); } };
  return <AuthCard eyebrow="First-run setup" title="Create the installation owner" description="Use the one-time setup token printed by the Qlytt server. Registration closes after this account is created." footer="The setup token is consumed once. Password recovery remains a local server operation."><form className="space-y-5" onSubmit={submit}><FormField name="setupToken" label="Setup token" autoComplete="off" required hint="Read this once from the Qlytt startup logs." /><FormField name="displayName" label="Display name" autoComplete="name" required /><FormField name="username" label="Username" autoComplete="username" required /><FormField name="password" label="Password" type="password" autoComplete="new-password" minLength={12} required hint="Use at least 12 characters." /><FormField name="confirmPassword" label="Confirm password" type="password" autoComplete="new-password" minLength={12} required />{error ? <p role="alert" className="rounded-md border border-danger/20 bg-danger/10 p-3 text-sm text-danger">{error}</p> : null}<Button type="submit" variant="primary" className="w-full" disabled={loading}>{loading ? "Creating owner…" : "Create owner account"}</Button></form></AuthCard>;
}
