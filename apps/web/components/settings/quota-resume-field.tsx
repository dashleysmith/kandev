"use client";

import { useId } from "react";
import { useTranslation } from "react-i18next";
import { Switch } from "@kandev/ui/switch";
import {
  SettingsFieldDescription,
  SettingsFieldLabel,
} from "@/components/settings/settings-typography";

export function QuotaResumeField({
  enabled,
  savedEnabled,
  onChange,
}: {
  enabled: boolean;
  savedEnabled?: boolean;
  onChange: (enabled: boolean) => void;
}) {
  const { t } = useTranslation();
  const switchId = useId();
  const descriptionId = `${switchId}-description`;
  return (
    <div
      className="flex min-h-11 items-center justify-between gap-3 rounded-md border p-3"
      data-settings-dirty={savedEnabled !== undefined && enabled !== savedEnabled}
      data-settings-dirty-level="container"
      data-testid="quota-resume-field"
    >
      <div className="min-w-0 flex-1 space-y-1">
        <SettingsFieldLabel htmlFor={switchId}>
          {t("settings:resumeAfterQuotaReset")}
        </SettingsFieldLabel>
        <SettingsFieldDescription id={descriptionId}>
          {t("settings:resumeAfterQuotaResetHelper")}
        </SettingsFieldDescription>
      </div>
      <Switch
        id={switchId}
        checked={enabled}
        onCheckedChange={onChange}
        aria-describedby={descriptionId}
        className="cursor-pointer"
      />
    </div>
  );
}
