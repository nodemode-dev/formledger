import { onAndroid, saveOnAndroid, SAVE_LIMIT } from "../android";
import { h } from "./dom";
import { toast } from "./toast";

export async function deliverFile(blob: Blob, name: string): Promise<void> {
  if (onAndroid()) {
    const got = await saveOnAndroid(blob, name);
    if (got === "saved") toast({ id: "save", tone: "success", message: `Saved ${name}.` });
    else if (got === "failed") toast({ id: "save", tone: "danger", message: blob.size > SAVE_LIMIT ? `${name} is larger than 50 MB, too large to save on this device from here.` : `${name} could not be saved. Try again.` });
    return;
  }
  const url = URL.createObjectURL(blob);
  const a = h("a", { attrs: { href: url, download: name, hidden: "" } });
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
