-- +goose Up
-- Перевод шаблона «Силур» на новую двухуровневую модель (блоки -> атомы).
UPDATE templates SET blocks = '{
  "blocks": [
    {
      "id": "b-header",
      "type": "promo-banner",
      "layout": { "type": "vertical", "gap": 0 },
      "config": { "align": "left" },
      "cells": [
        {
          "atoms": [
            { "type": "image", "value": "", "config": { "width": "full", "alt": "Силур" } }
          ]
        }
      ]
    },
    {
      "id": "b-main",
      "type": "contacts",
      "layout": { "type": "columns", "columns": 2, "gap": 0 },
      "cells": [
        {
          "atoms": [
            { "type": "logo", "value": "", "config": { "width": 150, "alt": "sealur.ru", "align": "center", "href": "https://sealur.ru/" } }
          ],
          "borders": [ { "side": "right", "color": "#2f5581", "width": 3 } ],
          "padding": { "top": 0, "right": 20, "bottom": 0, "left": 0 },
          "width": 180
        },
        {
          "atoms": [
            { "type": "text", "value": "С уважением,", "config": {} },
            { "type": "name", "value": "{{name}}", "config": { "color": "#042e60", "weight": "bold" } },
            { "type": "text", "value": "{{position}} ООО «Силур»", "config": {} },
            { "type": "contact", "value": "{{email}}", "config": { "type": "email" }, "label": { "text": "E‑Mail:", "bold": true, "color": "#042e60" } },
            { "type": "contact", "value": "{{workPhone}}", "config": { "type": "phone" }, "label": { "text": "Тел.:", "bold": true, "color": "#042e60" } },
            { "type": "contact", "value": "{{mobile}}", "config": { "type": "mobile" }, "label": { "text": "Моб.тел.:", "bold": true, "color": "#042e60" } },
            { "type": "text", "value": "{{website}}", "config": {} }
          ],
          "padding": { "top": 0, "right": 0, "bottom": 0, "left": 30 }
        }
      ]
    },
    {
      "id": "b-edi",
      "type": "disclaimer",
      "layout": { "type": "vertical", "gap": 0 },
      "cells": [
        {
          "atoms": [
            { "type": "disclaimer", "value": "В качестве оператора ЭДО мы используем систему «Диадок» (от СКБ «Контур»)." },
            { "type": "disclaimer", "value": "Если вы пользуетесь ЭДО, вы можете выслать нам приглашение." }
          ]
        }
      ]
    }
  ]
}'::jsonb
WHERE name = 'Силур (по умолчанию)';

-- +goose Down
-- Откат возвращает старый плоский формат (не требуется для продакшена).
UPDATE templates SET blocks = '[
        {"type":"header","position":0,"row":"","config":{},"variables":{"values":[]}},
        {"type":"logo","position":1,"row":"r1","col":0,"config":{"borderColor":"#2f5581","href":"https://sealur.ru/"},"variables":{"logo":"","alt":"sealur.ru"}},
        {"type":"base","position":2,"row":"r1","col":1,"config":{"accentColor":"#042e60","company":"ООО «Силур»","showWebsite":true,"website":"https://sealur.ru/","websiteText":"www.sealur.ru"},"variables":{"name":"","position":"","email":"","greeting":"С уважением,","logo":"","alt":"sealur.ru","isLogoLink":false}},
        {"type":"phone","position":3,"row":"","config":{"accentColor":"#042e60"},"variables":{"workPhone":"","mobile":"","workLabel":"Тел.:","mobLabel":"Моб.тел.:","showTelegram":false,"showWhatsApp":false}},
        {"type":"edi","position":4,"row":"","config":{},"variables":{"text1":"В качестве оператора ЭДО мы используем систему «Диадок» (от СКБ «Контур»).","text2":"Если вы пользуетесь ЭДО, вы можете выслать нам приглашение."}}
    ]'::jsonb
WHERE name = 'Силур (по умолчанию)';