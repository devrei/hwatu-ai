import Image from "next/image";

import { cardName } from "@/lib/cards";

import styles from "./Card.module.css";

/** One hwatu card, named for screen readers in the page's language. */
export function Card({
  id,
  locale,
  small = false,
  large = false,
  lit = false,
}: {
  id: string;
  locale: string;
  small?: boolean;
  large?: boolean;
  lit?: boolean;
}) {
  const classes = [styles.card, small && styles.small, large && styles.large, lit && styles.lit].filter(Boolean).join(" ");
  return (
    <Image
      src={`${process.env.NEXT_PUBLIC_BASE_PATH ?? ""}/cards/${id}.webp`}
      alt={cardName(id, locale)}
      title={cardName(id, locale)}
      width={240}
      height={360}
      className={classes}
    />
  );
}
