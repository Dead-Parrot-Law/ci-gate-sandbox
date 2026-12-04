const userInput = new URLSearchParams(window.location.search).get("input");

document.getElementById("output").innerHTML = userInput;
