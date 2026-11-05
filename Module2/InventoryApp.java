package Module2;

import javax.swing.JOptionPane;

public class InventoryApp {

    public static void main(String[] args) {

        // Create two product objects.
        Product product1 = new Product("Laptop", 899.99, 5);
        Product product2 = new Product("Mouse", 25.99, 10);

        // Calculate the inventory value of each product.
        double value1 = product1.calculateInventoryValue();
        double value2 = product2.calculateInventoryValue();

        // Calculate the total inventory value.
        double total = value1 + value2;

        // Display the first product in the console.
        System.out.println("Product: " + product1.getName());
        System.out.println("Price: $" + String.format("%.2f", product1.getPrice()));
        System.out.println("Quantity: " + product1.getQuantity());
        System.out.println("Inventory Value: $" + String.format("%.2f", value1));

        System.out.println();

        // Display the second product in the console.
        System.out.println("Product: " + product2.getName());
        System.out.println("Price: $" + String.format("%.2f", product2.getPrice()));
        System.out.println("Quantity: " + product2.getQuantity());
        System.out.println("Inventory Value: $" + String.format("%.2f", value2));

        System.out.println();

        // Display the total inventory value.
        System.out.println("Total Inventory Value: $" + String.format("%.2f", total));

        // Create a graphical summary using JOptionPane.
        String message =
                "INVENTORY SUMMARY\n\n" +
                "Product: " + product1.getName() + "\n" +
                "Price: $" + String.format("%.2f", product1.getPrice()) + "\n" +
                "Quantity: " + product1.getQuantity() + "\n" +
                "Inventory Value: $" + String.format("%.2f", value1) + "\n\n" +
                "Product: " + product2.getName() + "\n" +
                "Price: $" + String.format("%.2f", product2.getPrice()) + "\n" +
                "Quantity: " + product2.getQuantity() + "\n" +
                "Inventory Value: $" + String.format("%.2f", value2) + "\n\n" +
                "Total Inventory Value: $" + String.format("%.2f", total);

        JOptionPane.showMessageDialog(null, message, "Inventory Application",
                JOptionPane.INFORMATION_MESSAGE);
    }
}