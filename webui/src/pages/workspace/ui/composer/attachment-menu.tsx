// Purpose: Offer image attachment, skill selection and command search from the composer's native action menu.
// Pattern: Astryx menu with a persistent file-input owner.
// Usage: Composer keeps the image picker mounted while menu actions close.
// Related: webui/src/pages/workspace/ui/composer/composer.tsx, webui/src/pages/workspace/ui/skills/skill-picker.tsx.

import { DropdownMenu, DropdownMenuItem } from '@astryxdesign/core/DropdownMenu';
import { FileInput } from '@astryxdesign/core/FileInput';
import { Icon } from '@astryxdesign/core/Icon';
import { IconButton } from '@astryxdesign/core/IconButton';
import { Kbd } from '@astryxdesign/core/Kbd';
import { VStack } from '@astryxdesign/core/Layout';
import { BookOpen, Command, ImagePlus, Plus } from 'lucide-react';
import { useRef } from 'react';
import { useLocale } from '@/shared/i18n';

export function AttachmentMenu({
  disabled,
  attach,
  openSkills,
  openPalette,
  maxFiles,
  maxSize,
}: {
  disabled: boolean;
  attach: (files: File[]) => void;
  openSkills: () => void;
  openPalette: () => void;
  maxFiles: number;
  maxSize: number;
}) {
  const t = useLocale();
  const input = useRef<HTMLInputElement>(null);
  return (
    <>
      <DropdownMenu
        placement="above"
        alignment="start"
        menuWidth={256}
        renderTrigger={(props) => (
          <IconButton
            {...props}
            label={t('composerMenu')}
            variant="attachment"
            icon={<Icon icon={Plus} />}
            isDisabled={disabled}
          />
        )}
      >
        <DropdownMenuItem
          label={t('attachment')}
          icon={ImagePlus}
          onClick={() => input.current?.click()}
        />
        <DropdownMenuItem label={t('browseSkills')} icon={BookOpen} onClick={openSkills} />
        <DropdownMenuItem
          label={t('commandPalette')}
          icon={Command}
          endContent={<Kbd keys="mod+k" />}
          onClick={openPalette}
        />
      </DropdownMenu>
      <VStack hidden>
        <FileInput
          ref={input}
          label={t('attachment')}
          value={null}
          accept="image/*"
          isMultiple
          maxFiles={maxFiles}
          maxSize={maxSize}
          onChange={(files) => {
            if (files) attach(Array.isArray(files) ? files : [files]);
          }}
        />
      </VStack>
    </>
  );
}
