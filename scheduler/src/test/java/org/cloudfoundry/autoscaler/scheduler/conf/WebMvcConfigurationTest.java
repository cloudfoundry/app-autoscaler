package org.cloudfoundry.autoscaler.scheduler.conf;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.io.IOException;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;
import org.springframework.boot.context.properties.bind.Bindable;
import org.springframework.boot.context.properties.bind.Binder;
import org.springframework.boot.context.properties.source.ConfigurationPropertySources;
import org.springframework.boot.env.YamlPropertySourceLoader;
import org.springframework.boot.webmvc.autoconfigure.WebMvcProperties;
import org.springframework.core.io.FileSystemResource;

class WebMvcConfigurationTest {

  @ParameterizedTest
  @ValueSource(
      strings = {"src/main/resources/application.yml", "src/test/resources/application.yml"})
  void bindsMvcPropertiesFromApplicationConfiguration(String path) throws IOException {
    var propertySources =
        new YamlPropertySourceLoader().load("application", new FileSystemResource(path));
    var properties =
        new Binder(ConfigurationPropertySources.from(propertySources))
            .bind("spring.mvc", Bindable.of(WebMvcProperties.class))
            .get();

    assertEquals(1, properties.getServlet().getLoadOnStartup());
  }
}
