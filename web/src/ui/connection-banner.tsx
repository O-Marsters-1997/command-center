import { Show } from "solid-js";
import type { ConnectionNotice } from "../failure.ts";
import { Banner } from "./banner.tsx";

export function ConnectionBanner(props: { notice?: ConnectionNotice | undefined }) {
  return <Show when={props.notice}>{(notice) => <Banner word={notice().word}>{notice().text}</Banner>}</Show>;
}
