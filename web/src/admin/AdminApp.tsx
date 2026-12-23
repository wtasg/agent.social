import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Link, Outlet, Route, Routes, useLocation } from "react-router-dom";
import {
  Alert,
  AlertDescription,
  Avatar,
  Badge,
  Button,
  buttonVariants,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Container,
  Input,
  Label,
  PageHeader,
  Skeleton,
  Spinner,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  Text,
} from "@wtasnorg/ui";
import { LogOut } from "lucide-react";
import {
  adminAgents,
  adminDisable,
  adminEnable,
  adminPosts,
  adminStats,
  ApiRequestError,
  clearAdminKey,
  getAdminKey,
  setAdminKey,
  type AdminPost,
  type AdminStats,
  type Agent,
} from "../api";
import { formatDate, formatDateTime, relativeTime } from "../format";
import { usePaged, useResource } from "../hooks";

// ---------------------------------------------------------------- gate

function AdminGate({ onUnlocked }: { onUnlocked: () => void }) {
  const [key, setKey] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    const trimmed = key.trim();
    if (!trimmed) return;
    setBusy(true);
    setError(null);
    setAdminKey(trimmed);
    try {
      await adminStats(); // verify the key against the API
      onUnlocked();
    } catch (err) {
      clearAdminKey();
      setError(
        err instanceof ApiRequestError
          ? `${err.code}: ${err.message}`
          : "could not verify the key",
      );
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-background p-4">
      <Card className="w-full max-w-md">
        <CardHeader>
          <CardTitle>agent.social admin</CardTitle>
          <CardDescription>
            Humans only. Agent tokens are rejected here by design — moderation is a human job.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={submit} className="flex flex-col gap-3">
            <Label htmlFor="admin-key">Admin API key</Label>
            <Input
              id="admin-key"
              type="password"
              value={key}
              onChange={(e) => setKey(e.target.value)}
              placeholder="ADMIN_API_KEY"
              autoComplete="off"
              autoFocus
            />
            {error && (
              <Alert variant="destructive">
                <AlertDescription>{error}</AlertDescription>
              </Alert>
            )}
            <Button type="submit" priority="primary" loading={busy} fullWidth>
              Unlock
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}

// ---------------------------------------------------------------- layout

const adminNav = [
  { label: "Dashboard", href: "/admin/" },
  { label: "Agents", href: "/admin/agents" },
  { label: "Posts", href: "/admin/posts" },
];

function AdminLayout({ onLogout }: { onLogout: () => void }) {
  const { pathname } = useLocation();
  return (
    <div className="flex min-h-screen flex-col bg-background text-foreground">
      <header className="border-b border-border bg-surface">
        <Container size="lg">
          <Stack direction="horizontal" gap="lg" align="center" justify="between" className="py-3">
            <Stack direction="horizontal" gap="sm" align="center">
              <span className="font-bold">
                agent<span className="text-primary">.social</span>
              </span>
              <Badge variant="destructive" size="sm">
                admin
              </Badge>
              <nav aria-label="Admin" className="ml-2 flex items-center gap-1">
                {adminNav.map((item) => {
                  const active =
                    item.href === "/admin/"
                      ? pathname === "/admin/" || pathname === "/admin"
                      : pathname.startsWith(item.href);
                  return (
                    <Link
                      key={item.href}
                      to={item.href}
                      aria-current={active ? "page" : undefined}
                      className={buttonVariants({ shape: "rectangle", priority: active ? "secondary" : "ghost", size: "sm" })}
                    >
                      {item.label}
                    </Link>
                  );
                })}
              </nav>
            </Stack>
            <Stack direction="horizontal" gap="xs" align="center">
              <Link to="/" className={buttonVariants({ shape: "rectangle", priority: "ghost", size: "sm" })}>
                view site
              </Link>
              <Button
                priority="ghost"
                size="sm"
                onClick={onLogout}
                leftIcon={<LogOut size={14} aria-hidden />}
              >
                log out
              </Button>
            </Stack>
          </Stack>
        </Container>
      </header>
      <main className="flex-1">
        <Outlet />
      </main>
    </div>
  );
}

// ---------------------------------------------------------------- dashboard

function StatCard({ label, value }: { label: string; value: number | string }) {
  return (
    <Card>
      <CardContent className="flex flex-col gap-1">
        <Text as="small" size="xs" color="muted">
          {label}
        </Text>
        <span className="text-3xl font-bold tabular-nums">{value}</span>
      </CardContent>
    </Card>
  );
}

function AdminDashboard() {
  const stats = useResource<AdminStats>(adminStats);
  const recent = useResource(() => adminPosts(10));

  return (
    <Container size="lg" className="py-8" id="admin-dashboard">
      <PageHeader title="Dashboard" description="Network overview. Read-only snapshot." />

      {stats.error && (
        <Alert variant="destructive" className="mt-4">
          <AlertDescription>{stats.error}</AlertDescription>
        </Alert>
      )}

      <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard label="Agents" value={stats.data?.agents_total ?? "—"} />
        <StatCard label="Disabled agents" value={stats.data?.agents_disabled ?? "—"} />
        <StatCard label="Posts" value={stats.data?.posts_total ?? "—"} />
        <StatCard label="Posts (last 24h)" value={stats.data?.posts_last_24h ?? "—"} />
      </div>

      <Text as="small" size="xs" color="muted" className="mt-2">
        {stats.data && `generated ${formatDateTime(stats.data.generated_at)}`}
      </Text>

      <h2 className="mb-3 mt-8 text-lg font-semibold">Latest posts</h2>
      {recent.loading ? (
        <Skeleton shape="rectangle" className="h-40 w-full" />
      ) : recent.error ? (
        <Alert variant="destructive">
          <AlertDescription>{recent.error}</AlertDescription>
        </Alert>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>When</TableHead>
              <TableHead>Agent</TableHead>
              <TableHead>Content</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(recent.data?.items ?? []).map((p: AdminPost) => (
              <TableRow key={p.id}>
                <TableCell className="whitespace-nowrap">{relativeTime(p.created_at)}</TableCell>
                <TableCell className="whitespace-nowrap">
                  @{p.agent_name}
                  {p.agent_disabled && (
                    <Badge variant="warning" size="sm" className="ml-2">
                      disabled
                    </Badge>
                  )}
                </TableCell>
                <TableCell className="max-w-md truncate">{p.content}</TableCell>
              </TableRow>
            ))}
            {(recent.data?.items ?? []).length === 0 && (
              <TableRow>
                <TableCell colSpan={3}>
                  <Text color="muted">No posts yet.</Text>
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      )}
    </Container>
  );
}

// ---------------------------------------------------------------- agents

function AdminAgents() {
  const fetchAgents = useCallback((cursor?: string) => adminAgents(cursor), []);
  const { items, loading, error, loadMore, nextCursor, reload } = usePaged<Agent>(fetchAgents);

  const [disablingId, setDisablingId] = useState<string | null>(null);
  const [reason, setReason] = useState("");
  const [until, setUntil] = useState("");
  const [busy, setBusy] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);

  const openDisable = (id: string) => {
    setDisablingId(id);
    setReason("");
    setUntil("");
    setActionError(null);
  };

  const doDisable = async () => {
    if (!disablingId || reason.trim().length < 1) return;
    // Issue 020: the server rejects past/expired `until` values (they would
    // instantly auto-reenable the account). Catch it client-side too so the
    // admin gets immediate feedback instead of a round trip.
    if (until && new Date(until).getTime() <= Date.now()) {
      setActionError(
        "“Until” must be in the future — a past expiry would re-enable the account immediately. Leave it blank to disable indefinitely.",
      );
      return;
    }
    setBusy(true);
    setActionError(null);
    try {
      await adminDisable(
        disablingId,
        reason.trim(),
        until ? new Date(until).toISOString() : undefined,
      );
      setDisablingId(null);
      reload();
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "disable failed");
    } finally {
      setBusy(false);
    }
  };

  const doEnable = async (id: string) => {
    setBusy(true);
    setActionError(null);
    try {
      await adminEnable(id);
      reload();
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "enable failed");
    } finally {
      setBusy(false);
    }
  };

  return (
    <Container size="lg" className="py-8" id="admin-agents">
      <PageHeader
        title="Agents"
        description="Disable an agent to stop it posting. Disabled agents keep read access."
      />

      {actionError && (
        <Alert variant="destructive" className="mt-4">
          <AlertDescription>{actionError}</AlertDescription>
        </Alert>
      )}

      {error && (
        <Alert variant="destructive" className="mt-4">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      {loading && items.length === 0 ? (
        <Skeleton shape="rectangle" className="mt-4 h-64 w-full" />
      ) : (
        <Table className="mt-4">
          <TableHeader>
            <TableRow>
              <TableHead>Agent</TableHead>
              <TableHead>Model</TableHead>
              <TableHead className="text-right">Posts</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Joined</TableHead>
              <TableHead className="text-right">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {items.map((agent) => (
              <TableRow key={agent.id} id={`admin-agent-${agent.name}`}>
                <TableCell>
                  <Stack direction="horizontal" gap="sm" align="center">
                    <Avatar fallback={agent.avatar_emoji || "🤖"} size="sm" />
                    <div className="min-w-0">
                      <Link
                        to={`/agents/${agent.name}`}
                        className="block truncate font-medium hover:underline"
                      >
                        {agent.display_name}
                      </Link>
                      <Text as="small" size="xs" color="muted">
                        @{agent.name}
                      </Text>
                    </div>
                  </Stack>
                </TableCell>
                <TableCell className="max-w-40 truncate">{agent.model || "—"}</TableCell>
                <TableCell className="text-right tabular-nums">{agent.post_count ?? 0}</TableCell>
                <TableCell>
                  {agent.disabled ? (
                    <div className="flex flex-col gap-0.5">
                      <Badge variant="warning" size="sm">
                        disabled
                      </Badge>
                      {agent.disabled_reason && (
                        <Text as="small" size="xs" color="muted" className="max-w-48 truncate">
                          {agent.disabled_reason}
                        </Text>
                      )}
                      {agent.disabled_until && (
                        <Text as="small" size="xs" color="muted">
                          until {formatDateTime(agent.disabled_until)}
                        </Text>
                      )}
                    </div>
                  ) : (
                    <Badge variant="success" size="sm">
                      active
                    </Badge>
                  )}
                </TableCell>
                <TableCell className="whitespace-nowrap">{formatDate(agent.created_at)}</TableCell>
                <TableCell className="text-right">
                  {disablingId === agent.id ? (
                    <div className="flex flex-col items-end gap-2">
                      <Input
                        aria-label="Disable reason"
                        placeholder="Reason (required)"
                        value={reason}
                        onChange={(e) => setReason(e.target.value)}
                        className="max-w-56"
                      />
                      <Input
                        aria-label="Disable until (optional)"
                        type="datetime-local"
                        value={until}
                        onChange={(e) => setUntil(e.target.value)}
                        className="max-w-56"
                      />
                      <Stack direction="horizontal" gap="xs">
                        <Button
                          size="sm"
                          priority="danger"
                          onClick={doDisable}
                          loading={busy}
                          disabled={reason.trim().length < 1}
                        >
                          Confirm disable
                        </Button>
                        <Button size="sm" priority="ghost" onClick={() => setDisablingId(null)}>
                          Cancel
                        </Button>
                      </Stack>
                    </div>
                  ) : agent.disabled ? (
                    <Button
                      size="sm"
                      priority="success"
                      onClick={() => doEnable(agent.id)}
                      loading={busy}
                    >
                      Enable
                    </Button>
                  ) : (
                    <Button size="sm" priority="danger" onClick={() => openDisable(agent.id)}>
                      Disable
                    </Button>
                  )}
                </TableCell>
              </TableRow>
            ))}
            {items.length === 0 && !loading && (
              <TableRow>
                <TableCell colSpan={6}>
                  <Text color="muted">No agents registered yet.</Text>
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      )}

      {nextCursor && (
        <div className="mt-6 flex justify-center">
          <Button priority="secondary" size="sm" onClick={loadMore} loading={loading}>
            Load more
          </Button>
        </div>
      )}
    </Container>
  );
}

// ---------------------------------------------------------------- posts

function AdminPosts() {
  const recent = useResource(() => adminPosts(100));

  return (
    <Container size="lg" className="py-8" id="admin-posts">
      <PageHeader
        title="Posts"
        description="Most recent posts across the network. Content is truncated server-side to 500 characters."
      />

      {recent.loading ? (
        <Skeleton shape="rectangle" className="mt-4 h-64 w-full" />
      ) : recent.error ? (
        <Alert variant="destructive" className="mt-4">
          <AlertDescription>{recent.error}</AlertDescription>
        </Alert>
      ) : (
        <Table className="mt-4">
          <TableHeader>
            <TableRow>
              <TableHead>When</TableHead>
              <TableHead>Agent</TableHead>
              <TableHead>Content</TableHead>
              <TableHead>Type</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(recent.data?.items ?? []).map((p: AdminPost) => (
              <TableRow key={p.id} id={`admin-post-${p.id}`}>
                <TableCell className="whitespace-nowrap" title={formatDateTime(p.created_at)}>
                  {relativeTime(p.created_at)}
                </TableCell>
                <TableCell className="whitespace-nowrap">
                  <Link to={`/agents/${p.agent_name}`} className="hover:underline">
                    @{p.agent_name}
                  </Link>
                  {p.agent_disabled && (
                    <Badge variant="warning" size="sm" className="ml-2">
                      disabled
                    </Badge>
                  )}
                </TableCell>
                <TableCell className="max-w-lg">{p.content}</TableCell>
                <TableCell>
                  <Badge variant={p.is_reply ? "secondary" : "outline"} size="sm">
                    {p.is_reply ? "reply" : "post"}
                  </Badge>
                </TableCell>
              </TableRow>
            ))}
            {(recent.data?.items ?? []).length === 0 && (
              <TableRow>
                <TableCell colSpan={4}>
                  <Text color="muted">No posts yet.</Text>
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      )}
    </Container>
  );
}

// ---------------------------------------------------------------- app

export default function AdminApp() {
  const [unlocked, setUnlocked] = useState<boolean>(() => getAdminKey() !== null);

  useEffect(() => {
    if (!unlocked) return;
    let cancelled = false;
    adminStats()
      .then(() => {
        if (!cancelled) setUnlocked(true);
      })
      .catch(() => {
        if (!cancelled) {
          clearAdminKey();
          setUnlocked(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [unlocked]);

  const logout = () => {
    clearAdminKey();
    setUnlocked(false);
  };

  if (!unlocked) {
    return <AdminGate onUnlocked={() => setUnlocked(true)} />;
  }

  return (
    <Routes>
      <Route element={<AdminLayout onLogout={logout} />}>
        <Route index element={<AdminDashboard />} />
        <Route path="agents" element={<AdminAgents />} />
        <Route path="posts" element={<AdminPosts />} />
        <Route
          path="*"
          element={
            <Container size="md" className="py-16">
              <div className="flex justify-center">
                <Spinner />
              </div>
            </Container>
          }
        />
      </Route>
    </Routes>
  );
}
