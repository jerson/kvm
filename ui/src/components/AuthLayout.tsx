import { useLocation, useNavigation, useSearchParams } from "react-router";

import { Button, LinkButton } from "@components/Button";
import { FlowPage } from "@components/FlowPage";
import { GoogleIcon } from "@components/Icons";
import { CLOUD_API } from "@/ui.config";
import { OIDCSignIn, useAuthProviders } from "@components/OIDCSignIn";

interface AuthLayoutProps {
  title: string;
  description: string;
  cta: string;
  ctaHref: string;
  action?: string;
  mode?: "login" | "signup";
}

export default function AuthLayout({
  title,
  description,
  cta,
  ctaHref,
  action,
  mode = "login",
}: AuthLayoutProps) {
  const [sq] = useSearchParams();
  const location = useLocation();

  const returnTo = sq.get("returnTo") || location.state?.returnTo;
  const deviceId = sq.get("deviceId") || location.state?.deviceId;
  const navigation = useNavigation();
  const { config, error, retry } = useAuthProviders();
  const showGoogle = config?.providers.includes("google");

  return (
    <FlowPage
      title={title}
      description={description}
      step={deviceId ? { current: 0, total: 2 } : undefined}
      action={<LinkButton to={ctaHref} text={cta} theme="blank" size="SM" />}
    >
      {!config && !error ? (
        <p role="status" className="text-sm text-slate-500">
          Loading sign-in options…
        </p>
      ) : null}
      {error ? (
        <div role="alert" className="space-y-2 text-sm text-red-600 dark:text-red-400">
          <p>Could not load sign-in options.</p>
          <Button
            type="button"
            theme="light"
            size="SM"
            text="Try again"
            onClick={retry}
            data-testid="auth-providers-retry"
          />
        </div>
      ) : null}
      <OIDCSignIn
        providers={config?.oidc ?? []}
        deviceId={deviceId}
        returnTo={returnTo}
        mode={mode}
      />
      {showGoogle ? (
        <form action={`${CLOUD_API}/oidc/google`} method="POST">
          {deviceId ? <input type="hidden" name="deviceId" value={deviceId} /> : null}
          {returnTo ? <input type="hidden" name="returnTo" value={returnTo} /> : null}
          <Button
            size="LG"
            theme="light"
            fullWidth
            text={action ?? (mode === "signup" ? "Continue with Google" : "Sign in with Google")}
            LeadingIcon={GoogleIcon}
            textAlign="center"
            type="submit"
            loading={
              (navigation.state === "submitting" || navigation.state === "loading") &&
              navigation.formMethod?.toLowerCase() === "post" &&
              navigation.formAction?.includes("/oidc/google")
            }
          />
        </form>
      ) : null}
    </FlowPage>
  );
}
