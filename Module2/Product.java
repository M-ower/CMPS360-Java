package Module2;

public class Product {

    // Private attributes to store product information.
    private String name;
    private double price;
    private int quantity;

    // Constructor to initialize the product information.
    public Product(String name, double price, int quantity) {
        this.name = name;
        this.price = price;
        this.quantity = quantity;
    }

    // Calculate the total inventory value of this product.
    public double calculateInventoryValue() {
        return price * quantity;
    }

    // Return the product name.
    public String getName() {
        return name;
    }

    // Return the product price.
    public double getPrice() {
        return price;
    }

    // Return the product quantity.
    public int getQuantity() {
        return quantity;
    }
}
