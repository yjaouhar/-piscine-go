
find . -type f -name '*.sh' | sed 's/.sh$//' |tr -d "./" |cut -d 'f' -f2 | sort -r  
