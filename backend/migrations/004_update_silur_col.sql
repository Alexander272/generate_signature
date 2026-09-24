-- +goose Up
UPDATE templates SET blocks = '[
        {"type":"header","position":0,"row":"","config":{},"variables":{"values":[]}},
        {"type":"logo","position":1,"row":"r1","col":0,"config":{"borderColor":"#2f5581","href":"https://sealur.ru/"},"variables":{"logo":"","alt":"sealur.ru"}},
        {"type":"base","position":2,"row":"r1","col":1,"config":{"accentColor":"#042e60","company":"ООО «Силур»","showWebsite":true,"website":"https://sealur.ru/","websiteText":"www.sealur.ru"},"variables":{"name":"","position":"","email":"","greeting":"С уважением,","logo":"","alt":"sealur.ru","isLogoLink":false}},
        {"type":"phone","position":3,"row":"","config":{"accentColor":"#042e60"},"variables":{"workPhone":"","mobile":"","workLabel":"Тел.:","mobLabel":"Моб.тел.:","showTelegram":false,"showWhatsApp":false}},
        {"type":"edi","position":4,"row":"","config":{},"variables":{"text1":"В качестве оператора ЭДО мы используем систему «Диадок» (от СКБ «Контур»).","text2":"Если вы пользуетесь ЭДО, вы можете выслать нам приглашение."}},
        {"type":"links","position":5,"row":"","config":{"columns":2,"accentColor":"#042e60","bgColor":"#f2f6ff"},"variables":{"title":"Наши ресурсы","links":[{"label":"www.sealur.ru","link":"https://sealur.ru/"},{"label":"Портал","link":"https://portal.sealur.ru"}]}}
    ]'::jsonb
WHERE name = 'Силур (по умолчанию)';

-- +goose Down
UPDATE templates SET blocks = '[
        {"type":"header","position":0,"row":"","config":{},"variables":{"values":[]}},
        {"type":"logo","position":1,"row":"r1","config":{"borderColor":"#2f5581","href":"https://sealur.ru/"},"variables":{"logo":"","alt":"sealur.ru"}},
        {"type":"base","position":2,"row":"r1","config":{"accentColor":"#042e60","company":"ООО «Силур»","showWebsite":true,"website":"https://sealur.ru/","websiteText":"www.sealur.ru"},"variables":{"name":"","position":"","email":"","greeting":"С уважением,","logo":"","alt":"sealur.ru","isLogoLink":false}},
        {"type":"phone","position":3,"row":"","config":{"accentColor":"#042e60"},"variables":{"workPhone":"","mobile":"","workLabel":"Тел.:","mobLabel":"Моб.тел.:","showTelegram":false,"showWhatsApp":false}},
        {"type":"edi","position":4,"row":"","config":{},"variables":{"text1":"В качестве оператора ЭДО мы используем систему «Диадок» (от СКБ «Контур»).","text2":"Если вы пользуетесь ЭДО, вы можете выслать нам приглашение."}},
        {"type":"links","position":5,"row":"","config":{"columns":2,"accentColor":"#042e60","bgColor":"#f2f6ff"},"variables":{"title":"Наши ресурсы","links":[{"label":"www.sealur.ru","link":"https://sealur.ru/"},{"label":"Портал","link":"https://portal.sealur.ru"}]}}
    ]'::jsonb
WHERE name = 'Силур (по умолчанию)';