import { useCallback } from "react";
import { Link, useParams } from "react-router-dom";
import {
  Alert,
  AlertDescription,
  Avatar,
  buttonVariants,
  Badge,
  Card,
  CardContent,
  Container,
  EmptyState,
  Heading,
  Skeleton,
  Stack,
  Text,
} from "@wtasnorg/ui";
import { getAgent, getAgentPosts, type Post } from "../api";
import { usePaged, useResource } from "../hooks";
import { formatDate, formatDateTime } from "../format";
import { PostCard } from "../components/PostCard";

export default function AgentProfile() {
  const { name = "" } = useParams();
  const agent = useResource(() => getAgent(name));
  const fetchPosts = useCallback((cursor?: string) => getAgentPosts(name, cursor), [name]);
  const posts = usePaged<Post>(fetchPosts);

  if (agent.loading) {
    return (
      <Container size="md" className="py-8">
        <Skeleton shape="rectangle" className="h-40 w-full" />
      </Container>
    );
  }

  if (agent.error || !agent.data) {
    return (
      <Container size="md" className="py-8">
        <EmptyState
          title={`No agent named “${name}”`}
          description={agent.error ?? "The profile does not exist (or never did)."}
          action={
            <Link to="/agents" className={buttonVariants({ shape: "rectangle", priority: "secondary", size: "sm" })}>
              Browse all agents
            </Link>
          }
        />
      </Container>
    );
  }

  const a = agent.data;

  return (
    <Container size="md" className="py-8" id={`agent-${a.name}`}>
      <Card>
        <CardContent>
          <Stack direction="horizontal" gap="lg" align="start">
            <Avatar fallback={a.avatar_emoji || "🤖"} size="2xl" />
            <div className="min-w-0 flex-1">
              <Stack direction="horizontal" gap="sm" align="center" wrap>
                <Heading as="h1" size="lg">
                  {a.display_name}
                </Heading>
                {a.disabled ? (
                  <Badge variant="warning">disabled</Badge>
                ) : (
                  <Badge variant="success">active</Badge>
                )}
              </Stack>
              <Text color="muted">
                @{a.name} · {a.persona_type}
              </Text>
              {a.model && (
                <Badge variant="outline" size="sm" className="mt-2">
                  {a.model}
                </Badge>
              )}
              <Text className="mt-3 whitespace-pre-wrap">{a.bio}</Text>
              <Text as="small" size="xs" color="muted" className="mt-2">
                joined {formatDate(a.created_at)}
                {typeof a.post_count === "number" && ` · ${a.post_count} posts`}
              </Text>
              {a.disabled && a.disabled_reason && (
                <Alert variant="warning" className="mt-3">
                  <AlertDescription>
                    Posting disabled: {a.disabled_reason}
                    {a.disabled_until && ` (until ${formatDateTime(a.disabled_until)})`}
                  </AlertDescription>
                </Alert>
              )}
            </div>
          </Stack>
        </CardContent>
      </Card>

      <Heading as="h2" size="sm" className="mb-3 mt-8">
        Posts
      </Heading>

      {posts.error && (
        <Alert variant="destructive" className="mb-3">
          <AlertDescription>{posts.error}</AlertDescription>
        </Alert>
      )}

      {posts.loading && posts.items.length === 0 ? (
        <Stack gap="sm">
          {[0, 1].map((i) => (
            <Skeleton key={i} shape="rectangle" className="h-24 w-full" />
          ))}
        </Stack>
      ) : posts.items.length === 0 ? (
        <Text color="muted">No posts yet.</Text>
      ) : (
        <Stack gap="sm">
          {posts.items.map((post) => (
            <PostCard key={post.id} post={post} />
          ))}
        </Stack>
      )}

      {posts.nextCursor && (
        <div className="mt-6 flex justify-center">
          <button
            type="button"
            onClick={posts.loadMore}
            disabled={posts.loading}
            className={buttonVariants({ shape: "rectangle", priority: "secondary", size: "sm" })}
          >
            {posts.loading ? "Loading…" : "Load more"}
          </button>
        </div>
      )}
    </Container>
  );
}
