
package com.example.springboot;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class HelloController {

    @GetMapping("/")
    public String index() {
        return "Welcome to Ghaith's Car Parts Store!";
    }

    @GetMapping("/about")
    public String about() {
        return "We provide quality car parts for different vehicles.";
    }

    @GetMapping("/cars")
    public String cars() {
        return "Available Parts: Brake Pads, Oil Filters, Tires, and Batteries.";
    }

    @GetMapping("/status")
    public String status() {
        int currentHour = 14;

        if (currentHour >= 9 && currentHour < 17) {
            return "The car parts store is currently OPEN!";
        } else {
            return "The car parts store is currently CLOSED!";
        }
    }
}
