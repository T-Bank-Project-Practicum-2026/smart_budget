import { useNavigate } from "react-router-dom";
import Button from "../../../shared/ui/Button";
import HeaderButton from "../../../shared/ui/HeaderButton";
import styles from "./LandingPage.module.scss";
import LandingImage from "@shared/ui/logo/landing_image.png";
import {
  CATEGORIES,
  getCategoryIconUrl,
} from "@/features/operations/config/categories";
import { CategoryBadge } from "@/entities/category";

export function LandingPage() {
  const navigate = useNavigate();

  return (
    <div className={styles.page}>
      <div className={styles.title_section}>
        <div className={styles.title}>
          <div className={styles.title_text}>
            <h1>Умный бюджет</h1>
            <h2>
              Удобное web-приложение для ведения личного финансового учета
            </h2>
          </div>
          <div className={styles.buttons}>
            <Button onClick={() => navigate("/register", { replace: true })}>
              Начать
            </Button>
          </div>
        </div>
        <img src={LandingImage} />
      </div>

      <section className={styles.landing_section}>
        <h2>Доступные категории</h2>
        <div className={styles.categories_wrapper}>
          <div className={styles.categories_layout}>
            <div className={styles.marquee}>
              <div className={styles.track}>
                {CATEGORIES.map((category) => (
                  <CategoryBadge
                    key={category.id}
                    title={category.name}
                    color={category.color}
                    image={getCategoryIconUrl(category.id)}
                  />
                ))}
              </div>
              <div className={styles.track} aria-hidden="true">
                {CATEGORIES.map((category) => (
                  <CategoryBadge
                    key={`dup-${category.id}`}
                    title={category.name}
                    color={category.color}
                    image={getCategoryIconUrl(category.id)}
                  />
                ))}
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}
