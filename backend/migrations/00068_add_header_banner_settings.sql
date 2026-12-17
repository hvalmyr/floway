-- +goose Up
INSERT INTO page_content (key, label, value, type) VALUES
    ('header_banner_enabled', 'Показывать плашку', 'true', 'boolean'),
    ('header_banner_text', 'Текст плашки', 'У нас появились новогодние мастер-классы', 'text'),
    ('header_banner_background', 'Цвет фона плашки', '#743014', 'text'),
    ('header_banner_color', 'Цвет текста плашки', '#C9C3AC', 'text');

-- +goose Down
DELETE FROM page_content
WHERE key IN ('header_banner_enabled', 'header_banner_text', 'header_banner_background', 'header_banner_color');
