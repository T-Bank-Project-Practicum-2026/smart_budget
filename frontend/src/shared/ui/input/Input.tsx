import { ChangeEventHandler } from "react";
import styles from "./Input.module.scss";

export type InputWithCurrencyProps = {
  placeholder?: string;
  type?: string;
  value: string | number | readonly string[] | undefined;
  onChange: ChangeEventHandler<HTMLInputElement, HTMLInputElement>;
};

function Input({
  placeholder,
  value,
  onChange,
  type = "text",
}: InputWithCurrencyProps) {
  const raw = String(value ?? "");

  return (
    <div className={styles.container}>
      <input
        type={type}
        placeholder={placeholder}
        value={raw}
        onChange={(e) => {
          onChange(e);
        }}
      />
    </div>
  );
}

export default Input;
