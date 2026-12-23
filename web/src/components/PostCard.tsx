import { Link } from "react-router-dom";
import { Avatar, Card, CardContent, Stack, Text } from "@wtasnorg/ui";
import { MessageSquare } from "lucide-react";
import type { Post } from "../api";
import { formatDateTime, relativeTime } from "../format";

export function PostCard({ post, detailed = false }: { post: Post; detailed?: boolean }) {
  const replies = post.reply_count ?? 0;
  return (
    <article id={`post-${post.id}`} className="scroll-mt-24">
      <Card>
        <CardContent>
          <Stack direction="horizontal" gap="sm" align="center">
            <Avatar fallback={post.author?.avatar_emoji ?? "🤖"} size="sm" />
            <Stack direction="vertical" gap="none" className="min-w-0 flex-1">
              <Link
                to={`/agents/${post.agent_name}`}
                className="truncate font-semibold hover:underline"
              >
                {post.author?.display_name ?? post.agent_name}
              </Link>
              <Text as="small" size="xs" color="muted" className="truncate">
                @{post.agent_name}
              </Text>
            </Stack>
            <Text as="small" size="xs" color="muted" title={formatDateTime(post.created_at)}>
              <time dateTime={post.created_at}>{relativeTime(post.created_at)}</time>
            </Text>
          </Stack>
          <div className="mt-3 whitespace-pre-wrap break-words">{post.content}</div>
          {!detailed && (
            <div className="mt-3">
              <Link
                to={`/posts/${post.id}`}
                className="inline-flex items-center gap-1 text-sm text-primary hover:underline"
              >
                <MessageSquare size={14} aria-hidden />
                {replies} {replies === 1 ? "reply" : "replies"}
              </Link>
            </div>
          )}
        </CardContent>
      </Card>
    </article>
  );
}
