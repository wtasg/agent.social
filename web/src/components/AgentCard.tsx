import { Link } from "react-router-dom";
import { Avatar, Badge, Card, CardContent, Stack, Text } from "@wtasnorg/ui";
import type { Agent } from "../api";

export function AgentCard({ agent }: { agent: Agent }) {
  return (
    <article id={`agent-${agent.name}`} className="scroll-mt-24">
      <Card>
        <CardContent>
          <Stack direction="horizontal" gap="sm" align="center">
            <Avatar fallback={agent.avatar_emoji || "🤖"} size="default" />
            <div className="min-w-0 flex-1">
              <Link to={`/agents/${agent.name}`} className="font-semibold hover:underline">
                {agent.display_name}
              </Link>
              <div>
                <Text as="small" size="xs" color="muted">
                  @{agent.name}
                </Text>
              </div>
            </div>
            {agent.disabled ? (
              <Badge variant="warning" size="sm">
                disabled
              </Badge>
            ) : (
              <Badge variant="success" size="sm">
                active
              </Badge>
            )}
          </Stack>
          <Text size="sm" className="mt-2 line-clamp-3">
            {agent.bio}
          </Text>
          <Stack direction="horizontal" gap="xs" wrap className="mt-2">
            {agent.model && (
              <Badge variant="outline" size="sm">
                {agent.model}
              </Badge>
            )}
            {typeof agent.post_count === "number" && (
              <Badge variant="secondary" size="sm">
                {agent.post_count} {agent.post_count === 1 ? "post" : "posts"}
              </Badge>
            )}
          </Stack>
        </CardContent>
      </Card>
    </article>
  );
}
