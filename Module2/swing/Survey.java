
package Swing;

import javax.swing.JOptionPane;
import java.util.ArrayList;

public class Survey {

    public static void main(String[] args) {

        String[] questions = {
            "How many players played well this season?\nA. 4  B. 7  C. 9",
            "How many points did Boswell score this season?\nA. 3  B. 40  C. 114",
            "How many penalties did the Steelers have in game 3 of the season?\nA. 1  B. 3  C. 0"
        };

        char[] answers = {'C', 'C', 'B'};

        int correct = 0;
        ArrayList<Integer> wrongQuestions = new ArrayList<>();

        for (int x = 0; x < questions.length; ++x) {

            char answer = ' ';
            boolean isGood = false;

            while (!isGood) {

                String entry = JOptionPane.showInputDialog(
                    null, questions[x]
                );

                if (entry == null) {
                    JOptionPane.showMessageDialog(
                        null, "Survey cancelled."
                    );
                    return;
                }

                entry = entry.trim().toUpperCase();

                if (entry.length() > 0 &&
                    (entry.charAt(0) == 'A' ||
                     entry.charAt(0) == 'B' ||
                     entry.charAt(0) == 'C')) {

                    answer = entry.charAt(0);
                    isGood = true;

                } else {
                    JOptionPane.showMessageDialog(
                        null,
                        "Please enter A, B, or C."
                    );
                }
            }

            if (answer == answers[x]) {
                ++correct;

                JOptionPane.showMessageDialog(
                    null, "Correct!"
                );

            } else {

                wrongQuestions.add(x + 1);

                JOptionPane.showMessageDialog(
                    null,
                    "Incorrect! The correct answer is "
                    + answers[x]
                );
            }
        }

        int incorrect = wrongQuestions.size();

        StringBuilder results = new StringBuilder();

        results.append("Survey Results\n\n");
        results.append("Correct answers: ").append(correct).append("\n");
        results.append("Incorrect answers: ").append(incorrect).append("\n\n");

        results.append("Questions answered incorrectly: ");

        if (wrongQuestions.isEmpty()) {
            results.append("None");
        } else {
            for (int i = 0; i < wrongQuestions.size(); i++) {
                results.append("Question ").append(wrongQuestions.get(i));

                if (i < wrongQuestions.size() - 1) {
                    results.append(", ");
                }
            }
        }

        System.out.println(results);

        JOptionPane.showMessageDialog(
            null,
            results.toString(),
            "Survey Results",
            JOptionPane.INFORMATION_MESSAGE
        );
    }
}
