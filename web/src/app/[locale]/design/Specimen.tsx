import { getTranslations } from "next-intl/server";
import type { ReactNode } from "react";

import styles from "./page.module.css";

/**
 * One component on the design page: its name, where its styles live, what it
 * is for and where it is used, then the live example. The example is inert:
 * it cannot be focused or clicked.
 */
export async function Specimen({ name, code, wide = false, children }: { name: string; code: string; wide?: boolean; children: ReactNode }) {
  const t = await getTranslations("design");
  return (
    <figure className={`${styles.specimen} ${wide ? styles.wide : ""}`}>
      <figcaption>
        <b>{t(`specimens.${name}.name`)}</b>
        <code>{code}</code>
        <span>{t(`specimens.${name}.body`)}</span>
        <em>
          <strong>{t("usedOn")}</strong> {t(`specimens.${name}.used`)}
        </em>
      </figcaption>
      <div className={styles.stage} inert>
        {children}
      </div>
    </figure>
  );
}
