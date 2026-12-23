# Сборка расширения: make → signGen.zip (из этой папки или make -C thunderbird_plugin)

NAME  := signGen
ZIP   := $(NAME).zip
FILES := manifest.json config.js settings.js background.js options.html options.js README.md

.PHONY: all check clean

all: $(ZIP)

# Архив пересобирается только если менялись файлы расширения.
$(ZIP): $(FILES)
	@rm -f $@
	@zip -q -X $@ $(FILES)
	@echo "готово: $@"

# Проверка без сборки: синтаксис JS и валидность манифеста.
check:
	@for f in *.js; do node --check $$f || exit 1; done
	@python3 -c "import json;json.load(open('manifest.json'))"
	@echo "проверка пройдена"

clean:
	@rm -f $(ZIP)
	@echo "удалён $(ZIP)"
