export const methodLabel = (method: string): string => {
  switch (method) {
    case "cash":
      return "សាច់ប្រាក់";

    case "bank":
      return "ធនាគារ";

    case "card":
      return "កាត";

    default:
      return "មិនស្គាល់";
  }
};