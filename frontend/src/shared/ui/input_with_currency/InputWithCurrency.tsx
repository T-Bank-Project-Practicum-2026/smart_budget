import { ChangeEventHandler } from "react";
import styles from "./InputWithCurrency.module.scss";

export type InputWithCurrencyProps = {
  placeholder?: string;
  value: string | number | readonly string[] | undefined;
  onChange: ChangeEventHandler<HTMLInputElement, HTMLInputElement>;
};

const formatWithSpaces = (raw: string) => {
  if (raw === "") return "";
  const [intPart, fracPart] = raw.split(".");
  const grouped = intPart.replace(/\B(?=(\d{3})+(?!\d))/g, " ");
  return fracPart !== undefined ? `${grouped}.${fracPart}` : grouped;
};

const stripSpaces = (value: string) => value.replace(/\s/g, "");

function InputWithCurrency({
  placeholder,
  value,
  onChange,
}: InputWithCurrencyProps) {
  const raw = String(value ?? "");

  return (
    <div className={styles.container}>
      <input
        placeholder={placeholder}
        value={formatWithSpaces(raw)}
        onChange={(e) => {
          e.target.value = stripSpaces(e.target.value);
          onChange(e);
        }}
        inputMode="decimal"
      />
      <span>₽</span>
    </div>
  );
}

export default InputWithCurrency;
