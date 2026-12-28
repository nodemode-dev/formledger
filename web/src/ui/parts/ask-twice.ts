import { setText } from "../dom";

export function askTwice(button: HTMLButtonElement, label: HTMLElement, question: string, run: () => void): () => void {
  const text = label.textContent ?? "";
  let armed = false;
  const calm = () => {
    if (!armed) return;
    armed = false;
    button.classList.remove("is-armed");
    button.style.minInlineSize = "";
    setText(label, text);
  };
  button.addEventListener("click", (e) => {
    if (armed) {
      if (e.detail > 1) return;
      calm();
      run();
      return;
    }
    armed = true;
    button.style.minInlineSize = `${button.offsetWidth}px`;
    button.classList.add("is-armed");
    setText(label, question);
    button.focus();
  });
  button.addEventListener("blur", calm);
  return calm;
}
