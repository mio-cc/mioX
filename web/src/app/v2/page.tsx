import { redirect } from "next/navigation";

/** The product console; component probes live at their explicit /v2/* routes. */
export default function V2Page() {
  redirect("/v2/shell");
}
