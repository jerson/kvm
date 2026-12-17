import { DevicesIcon } from "@solar-icons/react/linear/devices";
import { Logout2Icon } from "@solar-icons/react/linear/logout-2";
import { UserCircleIcon } from "@solar-icons/react/linear/user-circle";
import { useCallback, useState } from "react";
import { useNavigate } from "react-router";

import api from "@/api";
import { cx } from "@/cva.config";
import { isOnDevice } from "@/main";
import { CLOUD_API, DEVICE_API } from "@/ui.config";
import LogoBlueIcon from "@assets/logo-blue.svg";
import LogoWhiteIcon from "@assets/logo-white.svg";
import { Button } from "@components/Button";
import Container from "@components/Container";
import { Menu } from "@components/Menu";
import { useLogoutTransition } from "@hooks/logout-transition";
import { useUiStore, useUserStore } from "@hooks/stores";
import usePhoneLayout from "@hooks/usePhoneLayout";
import { m } from "@localizations/messages.js";

interface UserProps {
  isLoggedIn: boolean;
  userEmail?: string;
  logoutProvider?: string;
  picture?: string;
  links?: { title: string; to: string }[];
}

export function NavbarBrand() {
  const isPhone = usePhoneLayout();
  return (
    <div className={cx("shrink-0 select-none", isPhone && "w-6 overflow-hidden")}>
      <img src={LogoBlueIcon} alt="JetKVM" className="h-6 max-w-none dark:hidden" />
      <img src={LogoWhiteIcon} alt="JetKVM" className="hidden h-6 max-w-none dark:block" />
    </div>
  );
}

export function NavbarUser({
  isLoggedIn,
  userEmail,
  logoutProvider,
  picture,
  links = [],
}: UserProps) {
  const setUser = useUserStore(state => state.setUser);
  const setDisableVideoFocusTrap = useUiStore(state => state.setDisableVideoFocusTrap);
  const [logoutBusy, setLogoutBusy] = useState(false);
  const navigate = useNavigate();
  const onLogout = useCallback(
    async (providerLogout = false) => {
      if (logoutBusy) return;
      setLogoutBusy(true);
      useLogoutTransition.getState().setPending(true);
      let leavingForProvider = false;
      try {
        const logoutUrl = isOnDevice ? `${DEVICE_API}/auth/logout` : `${CLOUD_API}/logout`;
        const res = await api.POST(
          logoutUrl,
          !isOnDevice && providerLogout ? { providerLogout: true } : undefined,
        );
        if (!res.ok) return;
        if (!isOnDevice && providerLogout) {
          const body = await res.json().catch(() => ({}));
          if (typeof body.redirectTo === "string") {
            try {
              const target = new URL(body.redirectTo);
              if (
                ["https:", "http:"].includes(target.protocol) &&
                !target.username &&
                !target.password
              ) {
                // Keep client auth stable until the full-document navigation.
                // Clearing it first can trigger a competing local auth redirect.
                // The server has already revoked this session.
                window.location.replace(target.href);
                leavingForProvider = true;
                return;
              }
            } catch {
              /* The local session is already cleared; finish locally. */
            }
          }
        }
        // Local logout stays local; device logout keeps its existing contract.
        setUser(null);
        navigate("/");
      } finally {
        if (!leavingForProvider) {
          useLogoutTransition.getState().setPending(false);
          setLogoutBusy(false);
        }
      }
    },
    [navigate, setUser, logoutBusy],
  );

  if (!isLoggedIn) return null;

  return (
    <div className="inline-flex shrink-0 items-center rounded-lg bg-surface p-0.5 [&_svg]:size-[18px]">
      <Menu
        label={m.navbar_account()}
        align="end"
        onOpenChange={setDisableVideoFocusTrap}
        items={[
          ...links.map(({ title, to }) => ({
            id: to,
            label: title,
            section: userEmail,
            icon: DevicesIcon,
            onSelect: () => void navigate(to),
          })),
          {
            id: "log-out",
            label: m.log_out(),
            section: userEmail,
            icon: Logout2Icon,
            disabled: logoutBusy,
            className: "min-h-11",
            onSelect: () => void onLogout(),
          },
          ...(!isOnDevice && logoutProvider
            ? [
                {
                  id: "log-out-provider",
                  label: m.log_out_provider({ provider: logoutProvider }),
                  section: userEmail,
                  icon: Logout2Icon,
                  disabled: logoutBusy,
                  className: "min-h-11",
                  onSelect: () => void onLogout(true),
                },
              ]
            : []),
        ]}
        trigger={props => (
          <Button
            {...props}
            size="XS"
            theme="blank"
            aria-label={m.navbar_account()}
            LeadingIcon={
              picture
                ? () => <img src={picture} alt="" className="size-[18px] rounded-full" />
                : UserCircleIcon
            }
          />
        )}
      />
    </div>
  );
}

export default function DashboardNavbar(user: UserProps) {
  return (
    <div className="w-full border-b border-line bg-column">
      <Container>
        <div className="flex h-14 items-center justify-between">
          <NavbarBrand />
          <NavbarUser {...user} />
        </div>
      </Container>
    </div>
  );
}
