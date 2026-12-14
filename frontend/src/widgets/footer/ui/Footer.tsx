import React from "react";
import styles from "./Footer.module.scss";
import HeaderButton from "../../../shared/ui/HeaderButton";
import { Link } from "react-router-dom";
import WalletIcon from "@shared/ui/logo/wallet.svg";

export function Footer() {
  return (
    <footer className={styles.layout}>
      <div className={styles.footer_header}>
        <div className={styles.title}>
          <div className={styles.logo}>
            <img src={WalletIcon} />
          </div>
          <span>Умный бюджет</span>
        </div>
      </div>
      <div className={styles.container}>
        <section className={styles.footer_section}>
          <span>Авторизация</span>
          <Link to="/login">Вход</Link>
          <Link to="/register">Регистрация</Link>
        </section>
        <section className={styles.footer_section}>
          <span>Страницы</span>
          <Link to="/">Лендинг</Link>
          <Link to="/budget">Бюджет</Link>
          <Link to="/goals">Цели</Link>
          <Link to="/profile">Профиль</Link>
        </section>
      </div>
    </footer>
  );
}
