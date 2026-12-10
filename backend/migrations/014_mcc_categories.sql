-- +goose Up
INSERT INTO app.categories (id, name, color) VALUES
    ('duty_free', 'Duty Free', '#0EA5E9'),
    ('flights', 'Авиабилеты', '#0284C7'),
    ('auto', 'Автоуслуги', '#475569'),
    ('gadgets', 'Гаджеты и техника', '#4F46E5'),
    ('kids', 'Детские товары', '#F59E0B'),
    ('trains', 'Ж/д билеты', '#0369A1'),
    ('pets', 'Животные', '#84CC16'),
    ('fuel', 'Заправки', '#B45309'),
    ('art', 'Искусство', '#A855F7'),
    ('carsharing', 'Каршеринг', '#1D4ED8'),
    ('cinema', 'Кино', '#E11D48'),
    ('books', 'Книги и канцтовары', '#D97706'),
    ('cosmetics', 'Косметика', '#EC4899'),
    ('beauty', 'Красота', '#F43F5E'),
    ('music', 'Музыка', '#8B5CF6'),
    ('education', 'Образование', '#10B981'),
    ('streaming', 'Онлайн-кинотеатры', '#BE123C'),
    ('toll_roads', 'Платные дороги', '#64748B'),
    ('gifts', 'Подарки и творчество', '#F97316'),
    ('home_repair', 'Ремонт и мебель', '#78716C'),
    ('sport', 'Спорттовары', '#059669'),
    ('taxi', 'Такси', '#EAB308'),
    ('fitness', 'Тренировки', '#14B8A6'),
    ('fastfood', 'Фастфуд', '#EA580C'),
    ('flowers', 'Цветы', '#FB7185'),
    ('digital', 'Цифровые товары', '#6366F1')
ON CONFLICT (id) DO NOTHING;

ALTER TABLE public.mcc_codes
    ADD COLUMN IF NOT EXISTS app_category_id text REFERENCES app.categories(id) ON DELETE SET NULL;

UPDATE public.mcc_codes AS m
SET app_category_id = ac.id
FROM public.categories AS pc
JOIN app.categories AS ac ON ac.name = CASE pc.name
    WHEN 'Рестораны' THEN 'Кафе и рестораны'
    WHEN 'Местный транспорт' THEN 'Транспорт'
    WHEN 'Аптеки' THEN 'Здоровье'
    WHEN 'Одежда и обувь' THEN 'Покупки'
    WHEN 'Кешбэк не начисляется' THEN 'Прочее'
    ELSE pc.name
END
WHERE pc.id = m.category_id;

CREATE INDEX IF NOT EXISTS idx_mcc_codes_app_category ON public.mcc_codes (mcc_code, app_category_id);

GRANT SELECT ON public.mcc_codes TO budget_api;

-- +goose Down
DROP INDEX IF EXISTS public.idx_mcc_codes_app_category;
ALTER TABLE public.mcc_codes DROP COLUMN IF EXISTS app_category_id;
DELETE FROM app.categories WHERE id IN (
    'duty_free', 'flights', 'auto', 'gadgets', 'kids', 'trains', 'pets',
    'fuel', 'art', 'carsharing', 'cinema', 'books', 'cosmetics', 'beauty',
    'music', 'education', 'streaming', 'toll_roads', 'gifts', 'home_repair',
    'sport', 'taxi', 'fitness', 'fastfood', 'flowers', 'digital'
);
