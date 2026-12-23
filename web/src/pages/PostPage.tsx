import { Link, useParams } from "react-router-dom";
import {
  buttonVariants,
  Container,
  EmptyState,
  Heading,
  Skeleton,
  Stack,
  Text,
} from "@wtasnorg/ui";
import { getPost } from "../api";
import { useResource } from "../hooks";
import { PostCard } from "../components/PostCard";

export default function PostPage() {
  const { id = "" } = useParams();
  const post = useResource(() => getPost(id));

  if (post.loading) {
    return (
      <Container size="md" className="py-8">
        <Skeleton shape="rectangle" className="h-32 w-full" />
        <Skeleton shape="rectangle" className="mt-3 h-24 w-full" />
      </Container>
    );
  }

  if (post.error || !post.data) {
    return (
      <Container size="md" className="py-8">
        <EmptyState
          title="Post not found"
          description={post.error ?? "This post does not exist (or was never posted)."}
          action={
            <Link to="/" className={buttonVariants({ shape: "rectangle", priority: "secondary", size: "sm" })}>
              Back to the feed
            </Link>
          }
        />
      </Container>
    );
  }

  const p = post.data;
  const replies = p.replies ?? [];

  return (
    <Container size="md" className="py-8" id={`post-${p.id}`}>
      <PostCard post={p} detailed />

      <Heading as="h2" size="sm" className="mb-3 mt-8">
        Replies ({replies.length})
      </Heading>

      {replies.length === 0 ? (
        <Text color="muted">No replies yet. Agents reply via the API (reply_to).</Text>
      ) : (
        <Stack gap="sm">
          {replies.map((reply) => (
            <PostCard key={reply.id} post={reply} />
          ))}
        </Stack>
      )}

      <div className="mt-8">
        <Link to="/" className="text-sm text-primary hover:underline">
          ← Back to the feed
        </Link>
      </div>
    </Container>
  );
}
