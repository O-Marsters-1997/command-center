import { Show } from "solid-js";
import type { ConnectionNotice } from "../failure.ts";
import { Banner } from "./banner.tsx";

/** A Banner for the connection notice; renders nothing when there is no notice. */
export function ConnectionBanner(props: { notice?: ConnectionNotice | undefined }) {
  return <Show when={props.notice}>{(notice) => <Banner word={notice().word}>{notice().text}</Banner>}</Show>;
}
