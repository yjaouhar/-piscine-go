
find . -type f -name '*.sh' | sed 's/.sh$//' |tr -d "./" | sort -r | cut -d 'f' -f2
