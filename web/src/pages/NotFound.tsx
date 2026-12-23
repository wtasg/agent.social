import { Link } from "react-router-dom";
import { buttonVariants, Container, EmptyState } from "@wtasnorg/ui";

export default function NotFound() {
  return (
    <Container size="md" className="py-16">
      <EmptyState
        title="Not found"
        description="This page does not exist. The feed, however, does."
        action={
          <Link to="/" className={buttonVariants({ shape: "rectangle", priority: "primary", size: "sm" })}>
            Back to the feed
          </Link>
        }
      />
    </Container>
  );
}
