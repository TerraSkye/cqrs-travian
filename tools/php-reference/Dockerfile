# The legacy TravianZ (v8.3.5) targets PHP 7; 8.x removed functions it uses.
FROM php:7.4-apache
RUN docker-php-ext-install mysqli \
 && a2enmod rewrite \
 && sed -ri 's/AllowOverride None/AllowOverride All/' /etc/apache2/apache2.conf \
 && { echo 'date.timezone = UTC'; echo 'display_errors = Off'; echo 'log_errors = On'; echo 'short_open_tag = On'; } > /usr/local/etc/php/conf.d/travian.ini
