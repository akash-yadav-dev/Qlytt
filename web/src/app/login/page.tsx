"use client";

import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { login } from "@/lib/api";
import { AuthCard } from "@/components/auth/auth-card";
import { FormField } from "@/components/auth/form-field";
import { Button } from "@/components/ui/button";

export default function LoginPage() {
  const router = useRouter();
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const submit = async (event: FormEvent<HTMLFormElement>) => { event.preventDefault(); setLoading(true); setError(""); const form = new FormData(event.currentTarget); try { await login(String(form.get("username")), String(form.get("password"))); router.replace("/"); } catch (caught) { setError(caught instanceof Error ? caught.message : String(caught)); } finally { setLoading(false); } };
  return <AuthCard eyebrow="Local account" title="Sign in to this installation" description="Your credentials are verified by this Qlytt server and are not sent elsewhere." footer="Lost access? Run the local Qlytt administrator password-reset command on the server."><form className="space-y-5" onSubmit={submit}><FormField name="username" label="Username" autoComplete="username" required /><FormField name="password" label="Password" type="password" autoComplete="current-password" required />{error ? <p role="alert" className="rounded-md border border-danger/20 bg-danger/10 p-3 text-sm text-danger">{error}</p> : null}<Button type="submit" variant="primary" className="w-full" disabled={loading}>{loading ? "Signing in…" : "Sign in"}</Button></form></AuthCard>;
}
